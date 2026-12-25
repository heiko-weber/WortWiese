package vocabulary

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExternalFilePrepareAndActivate(t *testing.T) {
	dir := t.TempDir()
	initial := filepath.Join(dir, "initial.csv")
	original := "id,word,kind\n1,Haus,word\n"
	if err := os.WriteFile(initial, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	library, err := NewLibrary(filepath.Join(dir, "lists"), initial, "", "")
	if err != nil {
		t.Fatal(err)
	}
	before, err := library.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	invalid := []byte("id,word,kind\n1,,word\n")
	if _, err := library.OpenExternal(before.Revision, "extern.csv", invalid); !errors.Is(err, ErrEditInvalid) {
		t.Fatalf("invalid input: %v", err)
	}
	external, err := library.OpenExternal(before.Revision, "extern.csv", []byte("id,word,kind\nx,Wald,word\n"))
	if err != nil || external.Entries[0].Word != "Wald" {
		t.Fatalf("open: %+v, %v", external, err)
	}
	sources, err := library.Sources()
	if err != nil || sources.Active != "__external__" || sources.ExternalName != "extern.csv" {
		t.Fatalf("sources: %+v, %v", sources, err)
	}
	draft := []Entry{{ID: "x", Word: "Wiese", Kind: "word"}, {Word: "Baum", Kind: "word"}}
	data, err := library.Prepare(external.Revision, draft)
	if err != nil || !strings.Contains(string(data), "Wiese") || !strings.Contains(string(data), "Baum") {
		t.Fatalf("prepare: %q, %v", data, err)
	}
	current, err := library.Snapshot()
	if err != nil || current.Revision != external.Revision || current.Entries[0].Word != "Wald" {
		t.Fatalf("prepare mutated source: %+v, %v", current, err)
	}
	if _, err := library.Prepare(before.Revision, draft); !errors.Is(err, ErrEditConflict) {
		t.Fatalf("stale draft: %v", err)
	}
	saved, err := library.OpenExternal(external.Revision, "ausgabe.csv", data)
	if err != nil || len(saved.Entries) != 2 || saved.Entries[0].Word != "Baum" || saved.Entries[0].ID == "" || saved.Entries[1].Word != "Wiese" {
		t.Fatalf("activate saved: %+v, %v", saved, err)
	}
	if contents, err := os.ReadFile(initial); err != nil || string(contents) != original {
		t.Fatalf("original changed: %q, %v", contents, err)
	}
	if _, err := library.OpenExternal(saved.Revision, "../escape.csv", data); !errors.Is(err, ErrEditInvalid) {
		t.Fatalf("unsafe filename: %v", err)
	}
}
