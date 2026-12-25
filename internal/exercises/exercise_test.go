package exercises

import (
	"slices"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/selection"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func makeSelection(t *testing.T, ids ...string) *selection.Selection {
	t.Helper()
	entries := []vocabulary.Entry{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	s, err := selection.New(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set(ids, true); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestGeneratePermutationAndReproducibility(t *testing.T) {
	s := makeSelection(t, "d", "a", "c")
	lengths := make(map[int]bool)
	for seed := int64(0); seed < 100; seed++ {
		first, err := Generate(s, seed)
		if err != nil {
			t.Fatal(err)
		}
		second, err := Generate(s, seed)
		if err != nil {
			t.Fatal(err)
		}
		if first.Seed() != seed || !slices.Equal(first.Order(), second.Order()) {
			t.Fatalf("seed %d did not reproduce order", seed)
		}
		if !slices.Equal(first.Fillers(), second.Fillers()) || len(first.Fillers()) != len(first.Order())-1 {
			t.Fatalf("seed %d did not reproduce the filler groups", seed)
		}
		for _, filler := range first.Fillers() {
			if len(filler) < 1 || len(filler) > 9 {
				t.Fatalf("invalid filler length %d", len(filler))
			}
			lengths[len(filler)] = true
			for _, letter := range filler {
				if letter < 'a' || letter > 'z' {
					t.Fatalf("invalid filler character %q", letter)
				}
			}
		}
		if !slices.Equal(first.SelectedIDs(), []string{"a", "c", "d"}) {
			t.Fatalf("wrong selection: %v", first.SelectedIDs())
		}
		order := first.Order()
		slices.Sort(order)
		if !slices.Equal(order, []string{"a", "c", "d"}) {
			t.Fatalf("seed %d produced invalid permutation: %v", seed, order)
		}
	}
	if !lengths[1] || !lengths[9] {
		t.Fatal("expected to exercise both filler-length boundaries")
	}
}

func TestEmptyAndSingleSelection(t *testing.T) {
	empty := makeSelection(t)
	if _, err := Generate(empty, 1); err == nil {
		t.Fatal("expected an error for an empty selection")
	}
	if _, err := GenerateRandom(nil); err == nil {
		t.Fatal("expected an error for a nil selection")
	}
	if _, err := GenerateRandom(empty); err == nil {
		t.Fatal("expected an error for an empty selection")
	}
	if _, err := (&Exercise{}).Reshuffle(); err == nil {
		t.Fatal("expected an error for an empty exercise")
	}
	single, err := Generate(makeSelection(t, "b"), 1)
	if err != nil {
		t.Fatal(err)
	}
	next, err := single.Reshuffle()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(next.Order(), []string{"b"}) || len(next.Fillers()) != 0 || next.Seed() == single.Seed() {
		t.Fatalf("unexpected single-word reshuffle: seed %d, order %v", next.Seed(), next.Order())
	}
}

func TestReshuffleProducesNewReproducibleOrder(t *testing.T) {
	s := makeSelection(t, "a", "b", "c")
	first, err := GenerateRandom(s)
	if err != nil {
		t.Fatal(err)
	}
	next, err := first.Reshuffle()
	if err != nil {
		t.Fatal(err)
	}
	if first.Seed() == next.Seed() || slices.Equal(first.Order(), next.Order()) {
		t.Fatal("reshuffle did not produce a new seed and order")
	}
	replayed, err := Generate(s, next.Seed())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(next.Order(), replayed.Order()) || !slices.Equal(next.Fillers(), replayed.Fillers()) {
		t.Fatal("reshuffled order cannot be reproduced from its seed")
	}
}

func TestExerciseRetainsImmutableSnapshot(t *testing.T) {
	s := makeSelection(t, "a", "c")
	exercise, err := Generate(s, 42)
	if err != nil {
		t.Fatal(err)
	}
	originalOrder := exercise.Order()
	originalFillers := exercise.Fillers()
	exercise.Order()[0] = "changed"
	exercise.SelectedIDs()[0] = "changed"
	exercise.Fillers()[0] = "changed"
	if err := s.Set([]string{"b", "c"}, true); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(exercise.Order(), originalOrder) || !slices.Equal(exercise.SelectedIDs(), []string{"a", "c"}) ||
		!slices.Equal(exercise.Fillers(), originalFillers) {
		t.Fatal("saved exercise changed with its inputs or returned slices")
	}
}
