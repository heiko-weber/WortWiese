package vocabulary

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func referenceCSV(count int) string {
	var b strings.Builder
	b.WriteString("id,word,kind\n")
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&b, "w%03d,Wort%d,word\n", i, i)
	}
	return b.String()
}

func TestLoadValidCSVAndUTF8(t *testing.T) {
	path := writeFile(t, "words.csv", "id,word,kind\n001,Äpfel,word\n002,die Zeit,phrase\n")
	entries, err := LoadEntries(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[1].Word != "die Zeit" {
		t.Fatalf("unexpected entries: %+v", entries)
	}
}

func TestLoadValidJSONDifferentSize(t *testing.T) {
	path := writeFile(t, "words.json", `[{"id":"a","word":"Haus","kind":"word"},{"id":"b","word":"die Straße","kind":"phrase"}]`)
	entries, err := LoadEntries(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries", len(entries))
	}
}

func TestRejectEmptyDuplicateAndInvalidID(t *testing.T) {
	tests := []struct {
		name    string
		content string
		field   string
	}{
		{"empty word", "id,word,kind\n1,,word\n", "word"},
		{"duplicate ID", "id,word,kind\n1,Haus,word\n1,Baum,word\n", "duplicate"},
		{"duplicate word", "id,word,kind\n1,Haus,word\n2,Haus,word\n", "duplicate"},
		{"invalid ID", "id,word,kind\nbad id,Haus,word\n", "id"},
		{"invalid kind", "id,word,kind\n1,Haus,satz\n", "kind"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, "bad.csv", tt.content)
			_, err := LoadEntries(path)
			if err == nil || !strings.Contains(err.Error(), tt.field) {
				t.Fatalf("expected field %q error, got %v", tt.field, err)
			}
		})
	}
}

func TestRejectMissingCSVColumnAndMalformedRow(t *testing.T) {
	path := writeFile(t, "bad.csv", "id,word\n1,Haus\n")
	if _, err := LoadEntries(path); err == nil || !strings.Contains(err.Error(), "kind") {
		t.Fatalf("expected missing kind error, got %v", err)
	}

	path = writeFile(t, "bad.csv", "id,word,kind\n1,Haus\n")
	if _, err := LoadEntries(path); err == nil {
		t.Fatal("expected malformed row error")
	}
}

func TestRejectInvalidUTF8(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.csv")
	if err := os.WriteFile(path, []byte{'i', 'd', ',', 'w', 'o', 'r', 'd', 0xff}, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadEntries(path); err == nil || !strings.Contains(err.Error(), "UTF-8") {
		t.Fatalf("expected UTF-8 error, got %v", err)
	}
}

func TestReferenceAndGeneralSizeChecks(t *testing.T) {
	csvPath := writeFile(t, "words.csv", referenceCSV(100))
	metaPath := writeFile(t, "meta.json", `{"source_name":"Test","source_url":"https://example.org","language":"de","version":"1","license":"Testlicense","entry_id_schema":"stable","reference":true,"reference_count":100}`)
	if _, err := Load(csvPath, metaPath); err != nil {
		t.Fatal(err)
	}

	shortMeta := writeFile(t, "meta.json", `{"source_name":"Test","source_url":"https://example.org","language":"de","version":"1","license":"Testlicense","entry_id_schema":"stable","reference":true,"reference_count":100}`)
	shortCSV := writeFile(t, "short.csv", "id,word,kind\n1,Haus,word\n")
	if _, err := Load(shortCSV, shortMeta); err == nil {
		t.Fatal("expected reference size error")
	}
}

func TestMissingMetadata(t *testing.T) {
	csvPath := writeFile(t, "words.csv", "id,word,kind\n1,Haus,word\n")
	metaPath := writeFile(t, "meta.json", `{"source_name":"Test","language":"de"}`)
	if _, err := Load(csvPath, metaPath); err == nil || !strings.Contains(err.Error(), "source_url") {
		t.Fatalf("expected missing metadata error, got %v", err)
	}
}

