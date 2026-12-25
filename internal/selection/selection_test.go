package selection

import (
	"reflect"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func testSelection(t *testing.T) *Selection {
	t.Helper()
	s, err := New([]vocabulary.Entry{
		{ID: "a", Word: "Haus"},
		{ID: "b", Word: "Baum"},
		{ID: "c", Word: "Katze"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func checkIDs(t *testing.T, s *Selection, want []string) {
	t.Helper()
	if got := s.IDs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("IDs() = %v, want %v", got, want)
	}
	if s.Count() != len(want) {
		t.Fatalf("Count() = %d, want %d", s.Count(), len(want))
	}
}

func TestSingleSelectionAndClear(t *testing.T) {
	s := testSelection(t)
	checkIDs(t, s, []string{})
	if err := s.Set([]string{"b"}, true); err != nil {
		t.Fatal(err)
	}
	checkIDs(t, s, []string{"b"})
	if !s.Contains("b") || s.Contains("a") {
		t.Fatal("incorrect selection membership")
	}
	if err := s.Set([]string{"b"}, false); err != nil {
		t.Fatal(err)
	}
	checkIDs(t, s, []string{})

	s.SelectAll()
	checkIDs(t, s, []string{"a", "b", "c"})
	s.Clear()
	checkIDs(t, s, []string{})
}

func TestFilteredActionsPreserveOtherSelections(t *testing.T) {
	s := testSelection(t)
	if err := s.Set([]string{"c"}, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Set([]string{"b", "a", "a"}, true); err != nil {
		t.Fatal(err)
	}
	checkIDs(t, s, []string{"a", "b", "c"})
	if err := s.Set([]string{"a", "b"}, false); err != nil {
		t.Fatal(err)
	}
	checkIDs(t, s, []string{"c"})
	if err := s.Set(nil, true); err != nil {
		t.Fatal(err)
	}
	checkIDs(t, s, []string{"c"})
}

func TestUnknownIDDoesNotPartiallyChangeSelection(t *testing.T) {
	s := testSelection(t)
	if err := s.Set([]string{"a"}, true); err != nil {
		t.Fatal(err)
	}
	for _, selected := range []bool{true, false} {
		err := s.Set([]string{"a", "b", "unknown"}, selected)
		if err == nil || !strings.Contains(err.Error(), "unknown") {
			t.Fatalf("expected unknown ID error, got %v", err)
		}
		checkIDs(t, s, []string{"a"})
	}
}

func TestInvalidVocabularyIDs(t *testing.T) {
	for _, entries := range [][]vocabulary.Entry{
		{{ID: ""}},
		{{ID: "a"}, {ID: "a"}},
	} {
		if _, err := New(entries); err == nil {
			t.Fatalf("expected invalid ID error for %+v", entries)
		}
	}
}

func TestSelectionDoesNotExposeInternalState(t *testing.T) {
	entries := []vocabulary.Entry{{ID: "a"}, {ID: "b"}}
	s, err := New(entries)
	if err != nil {
		t.Fatal(err)
	}
	entries[0].ID = "changed"
	s.SelectAll()
	ids := s.IDs()
	ids[0] = "changed"
	checkIDs(t, s, []string{"a", "b"})
}
