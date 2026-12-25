package vocabulary

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLibraryInitializesAndSwitchesSources(t *testing.T) {
	dir := t.TempDir()
	initial := filepath.Join(dir, "original.csv")
	edited := filepath.Join(dir, "edited.csv")
	sourceData := "id,word,kind\n1,Haus,word\n"
	editedData := "id,word,kind\n1,Wald,word\n"
	for name, data := range map[string]string{initial: sourceData, edited: editedData} {
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	libraryDir := filepath.Join(dir, "library")
	library, err := NewLibrary(libraryDir, initial, "", edited)
	if err != nil {
		t.Fatal(err)
	}
	first, err := library.Snapshot()
	if err != nil || !first.HasCopy || first.Entries[0].Word != "Wald" {
		t.Fatalf("initial snapshot: %+v, %v", first, err)
	}
	if data, err := os.ReadFile(edited); err != nil || string(data) != editedData {
		t.Fatalf("edited source changed: %q, %v", data, err)
	}
	if err := os.WriteFile(filepath.Join(libraryDir, "other.csv"), []byte(editedData), 0600); err != nil {
		t.Fatal(err)
	}
	sources, err := library.Sources()
	if err != nil || len(sources.Names) != 2 || sources.Active != "original.csv" {
		t.Fatalf("sources: %+v, %v", sources, err)
	}
	for _, invalid := range []string{"../other.csv", "original_bearbeitet.csv", "missing.csv"} {
		if _, err := library.Select(invalid, first.Revision); !errors.Is(err, ErrEditInvalid) {
			t.Fatalf("invalid source %q: %v", invalid, err)
		}
	}
	second, err := library.Select("other.csv", first.Revision)
	if err != nil || second.Entries[0].Word != "Wald" || second.Revision == first.Revision {
		t.Fatalf("select: %+v, %v", second, err)
	}
	if _, err := library.Save(first.Revision, first.Entries); !errors.Is(err, ErrEditConflict) {
		t.Fatalf("stale edit: %v", err)
	}
	if _, err := library.Select("original.csv", first.Revision); !errors.Is(err, ErrEditConflict) {
		t.Fatalf("stale selection: %v", err)
	}
	restarted, err := NewLibrary(libraryDir, filepath.Join(dir, "missing.csv"), "", "")
	if err != nil {
		t.Fatal(err)
	}
	after, err := restarted.Snapshot()
	if err != nil || after.SourcePath != filepath.Join(libraryDir, "other.csv") {
		t.Fatalf("restart: %+v, %v", after, err)
	}
}

func TestLibraryRejectsInvalidSourceWithoutSwitching(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "first.csv")
	if err := os.WriteFile(source, []byte("id,word,kind\n1,Haus,word\n"), 0600); err != nil {
		t.Fatal(err)
	}
	library, err := NewLibrary(filepath.Join(dir, "lists"), source, "", "")
	if err != nil {
		t.Fatal(err)
	}
	before, err := library.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lists", "invalid.csv"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := library.Select("invalid.csv", before.Revision); !errors.Is(err, ErrEditInvalid) {
		t.Fatalf("invalid file: %v", err)
	}
	after, err := library.Snapshot()
	if err != nil || after.Revision != before.Revision {
		t.Fatalf("active list changed: %+v, %v", after, err)
	}
}
