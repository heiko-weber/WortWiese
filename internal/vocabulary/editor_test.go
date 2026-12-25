package vocabulary

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditorSavesCopyWithoutChangingSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "words.csv")
	original := "id,word,kind\n1,Haus,word\n2,Baum,word\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	editor, err := NewEditor(path, "")
	if err != nil {
		t.Fatal(err)
	}
	before, err := editor.Snapshot()
	if err != nil || before.HasCopy || before.CopyName != "words_bearbeitet.csv" {
		t.Fatalf("unexpected source snapshot: %+v, %v", before, err)
	}
	after, err := editor.Save(before.Revision, []Entry{
		{ID: "1", Word: "Häuser", Kind: "word"},
		{Word: "die Zeit", Kind: "phrase"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !after.HasCopy || len(after.Entries) != 2 || after.Entries[1].ID != "1" ||
		after.Entries[1].Word != "Häuser" || !strings.HasPrefix(after.Entries[0].ID, "ww-") ||
		after.Entries[0].Kind != "phrase" || after.Revision == before.Revision {
		t.Fatalf("unexpected edited snapshot: %+v", after)
	}
	source, err := os.ReadFile(path)
	if err != nil || string(source) != original {
		t.Fatalf("source changed: %q, %v", source, err)
	}
	restarted, err := NewEditor(path, "")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := restarted.Snapshot()
	if err != nil || snapshot.Revision != after.Revision || snapshot.Entries[0] != after.Entries[0] {
		t.Fatalf("copy not preserved across restart: %+v, %v", snapshot, err)
	}
}

func TestEditorRejectsInvalidOrStaleChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.json")
	original := `[{"id":"a","word":"Haus","kind":"word"},{"id":"b","word":"Baum","kind":"word"}]`
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	editor, err := NewEditor(path, "")
	if err != nil {
		t.Fatal(err)
	}
	before, err := editor.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	for _, entries := range [][]Entry{
		nil,
		{{ID: "unknown", Word: "Baum", Kind: "word"}},
		{{ID: "a", Word: "", Kind: "word"}},
		{{ID: "a", Word: "Haus", Kind: "other"}},
		{{ID: "a", Word: "Haus", Kind: "word"}, {ID: "b", Word: "Haus", Kind: "word"}},
		{{ID: "a", Word: "Haus", Kind: "word"}, {ID: "a", Word: "Baum", Kind: "word"}},
	} {
		if _, err := editor.Save(before.Revision, entries); !errors.Is(err, ErrEditInvalid) {
			t.Fatalf("expected invalid input for %+v, got %v", entries, err)
		}
	}
	if _, err := os.Stat(path + "_bearbeitet.csv"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid input created a copy: %v", err)
	}
	if err := os.WriteFile(path, []byte(`[{"id":"a","word":"Weg","kind":"word"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Save(before.Revision, before.Entries); !errors.Is(err, ErrEditConflict) {
		t.Fatalf("expected conflict after external modification, got %v", err)
	}
}

func TestEditorProtectsExistingCopyAndExtraColumns(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "words.csv")
	source := "id,word,kind,note\n1,Haus,word,wichtig\n"
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	editor, err := NewEditor(path, "")
	if err != nil {
		t.Fatal(err)
	}
	before, err := editor.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Save(before.Revision, before.Entries); !errors.Is(err, ErrEditInvalid) || !strings.Contains(err.Error(), "zusätzlichen CSV-Spalten") {
		t.Fatalf("expected extra-column error, got %v", err)
	}
	copyPath := filepath.Join(dir, "words_bearbeitet.csv")
	if _, err := os.Stat(copyPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected copy: %v", err)
	}
	unrelated := "id,word,kind\nx,Fremd,word\n"
	if err := os.WriteFile(copyPath, []byte(unrelated), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewEditor(path, ""); err == nil || !strings.Contains(err.Error(), "nicht überschrieben") {
		t.Fatalf("expected unmarked copy error, got %v", err)
	}
	data, err := os.ReadFile(copyPath)
	if err != nil || string(data) != unrelated {
		t.Fatalf("existing file changed: %q, %v", data, err)
	}
}

func TestEditorMigratesLegacyCopyWithoutChangingIt(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "words.csv")
	source := "id,word,kind\n1,Haus,word\n"
	legacy := "id,word,kind\n1,Wald,word\n"
	legacyPath := path + ".bearbeitet.csv"
	for name, contents := range map[string]string{
		path: source, legacyPath: legacy, legacyPath + ".wortwiese": copyMarker,
	} {
		if err := os.WriteFile(name, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	editor, err := NewEditor(path, "")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := editor.Snapshot()
	if err != nil || snapshot.ActivePath != filepath.Join(dir, "words_bearbeitet.csv") ||
		!snapshot.HasCopy || snapshot.Entries[0].Word != "Wald" {
		t.Fatalf("migration: %+v, %v", snapshot, err)
	}
	snapshot.Entries[0].Word = "Wiese"
	if _, err := editor.Save(snapshot.Revision, snapshot.Entries); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{path: source, legacyPath: legacy, legacyPath + ".wortwiese": copyMarker} {
		got, err := os.ReadFile(name)
		if err != nil || string(got) != want {
			t.Fatalf("original file changed: %q, %q, %v", name, got, err)
		}
	}
	restarted, err := NewEditor(path, "")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err = restarted.Snapshot()
	if err != nil || snapshot.Entries[0].Word != "Wiese" {
		t.Fatalf("restart after migration: %+v, %v", snapshot, err)
	}
}

func TestEditorMigrationDoesNotOverwriteExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "words.csv")
	legacyPath := path + ".bearbeitet.csv"
	newPath := filepath.Join(dir, "words_bearbeitet.csv")
	for name, contents := range map[string]string{
		path: "id,word,kind\n1,Haus,word\n", legacyPath: "id,word,kind\n1,Wald,word\n",
		legacyPath + ".wortwiese": copyMarker, newPath: "unrelated",
	} {
		if err := os.WriteFile(name, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := NewEditor(path, ""); err == nil {
		t.Fatal("expected an error for an existing unmarked file")
	}
	for name, want := range map[string]string{legacyPath: "id,word,kind\n1,Wald,word\n", newPath: "unrelated"} {
		data, err := os.ReadFile(name)
		if err != nil || string(data) != want {
			t.Fatalf("file changed: %s: %q, %v", name, data, err)
		}
	}
}
func TestEditorSeparateCopiesForCSVAndJSON(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "words.csv")
	jsonPath := filepath.Join(dir, "words.json")
	if err := os.WriteFile(csvPath, []byte("id,word,kind\n1,Haus,word\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jsonPath, []byte(`[{"id":"2","word":"Baum","kind":"word"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	csvEditor, err := NewEditor(csvPath, "")
	if err != nil {
		t.Fatal(err)
	}
	jsonEditor, err := NewEditor(jsonPath, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, editor := range []*Editor{csvEditor, jsonEditor} {
		snapshot, err := editor.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := editor.Save(snapshot.Revision, snapshot.Entries); err != nil {
			t.Fatal(err)
		}
	}
	csvSnapshot, err := csvEditor.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	jsonSnapshot, err := jsonEditor.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if csvSnapshot.CopyName == jsonSnapshot.CopyName || csvSnapshot.Entries[0].Word != "Haus" || jsonSnapshot.Entries[0].Word != "Baum" {
		t.Fatalf("copies collide: %+v, %+v", csvSnapshot, jsonSnapshot)
	}
}

func TestEditorRejectsCopyBelongingToDifferentSource(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "words.json")
	csvPath := filepath.Join(dir, "words.json.csv")
	if err := os.WriteFile(jsonPath, []byte(`[{"id":"a","word":"Baum","kind":"word"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(csvPath, []byte("id,word,kind\nb,Haus,word\n"), 0600); err != nil {
		t.Fatal(err)
	}
	editor, err := NewEditor(jsonPath, "")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := editor.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Save(snapshot.Revision, snapshot.Entries); err != nil {
		t.Fatal(err)
	}
	if _, err := NewEditor(csvPath, ""); err == nil || !strings.Contains(err.Error(), "ungültige Markierung") {
		t.Fatalf("expected source collision error, got %v", err)
	}
	snapshot, err = editor.Snapshot()
	if err != nil || snapshot.Entries[0].Word != "Baum" {
		t.Fatalf("original copy changed: %+v, %v", snapshot, err)
	}
}
