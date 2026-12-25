package vocabulary

import (
	"encoding/csv"
	"reflect"
	"strings"
	"testing"
)

func TestPrepareChangesSortsGermanAlphabetically(t *testing.T) {
	entries := []Entry{
		{ID: "z", Word: "Zug", Kind: "word"},
		{ID: "o", Word: "Öl", Kind: "word"},
		{ID: "b", Word: "Banane", Kind: "word"},
		{ID: "ae", Word: "Äpfel", Kind: "word"},
		{ID: "a", Word: "Apfel", Kind: "word"},
	}
	data, err := prepareChanges(Snapshot{Entries: entries, path: "words.json"}, entries)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var words, ids []string
	for _, row := range rows[1:] {
		ids = append(ids, row[0])
		words = append(words, row[1])
	}
	if !reflect.DeepEqual(words, []string{"Apfel", "Äpfel", "Banane", "Öl", "Zug"}) ||
		!reflect.DeepEqual(ids, []string{"a", "ae", "b", "o", "z"}) {
		t.Fatalf("unexpected sorted output: %v (%v)", words, ids)
	}
	if entries[0].Word != "Zug" {
		t.Fatal("sorting changed the original entries")
	}
}
