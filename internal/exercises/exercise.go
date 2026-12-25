package exercises

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"fmt"
	"math/rand"
	"slices"

	"github.com/heiko-weber/WortWiese/internal/selection"
)

type Exercise struct {
	selectedIDs []string
	seed        int64
	order       []string
	fillers     []string
}

func Generate(selected *selection.Selection, seed int64) (*Exercise, error) {
	if selected == nil || selected.Count() == 0 {
		return nil, fmt.Errorf("mindestens ein Wort muss ausgewählt sein")
	}
	return generate(selected.IDs(), seed), nil
}

func GenerateRandom(selected *selection.Selection) (*Exercise, error) {
	if selected == nil || selected.Count() == 0 {
		return nil, fmt.Errorf("mindestens ein Wort muss ausgewählt sein")
	}
	seed, err := randomSeed()
	if err != nil {
		return nil, err
	}
	return Generate(selected, seed)
}

func generate(ids []string, seed int64) *Exercise {
	order := slices.Clone(ids)
	rng := rand.New(rand.NewSource(seed))
	// Fisher-Yates: the saved order is used instead of shuffling again.
	for i := len(order) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		order[i], order[j] = order[j], order[i]
	}
	const alphabet = "abcdefghijklmnopqrstuvwxyz"
	fillers := make([]string, len(order)-1)
	for i := range fillers {
		letters := make([]byte, 1+rng.Intn(9))
		for j := range letters {
			letters[j] = alphabet[rng.Intn(len(alphabet))]
		}
		fillers[i] = string(letters)
	}
	return &Exercise{selectedIDs: slices.Clone(ids), seed: seed, order: order, fillers: fillers}
}

func (e *Exercise) Reshuffle() (*Exercise, error) {
	if e == nil || len(e.selectedIDs) == 0 {
		return nil, fmt.Errorf("keine Übung zum Mischen vorhanden")
	}
	for i := 0; i < 128; i++ {
		seed, err := randomSeed()
		if err != nil {
			return nil, err
		}
		if seed == e.seed {
			continue
		}
		next := generate(e.selectedIDs, seed)
		if len(e.order) == 1 || !slices.Equal(e.order, next.order) {
			return next, nil
		}
	}
	return nil, fmt.Errorf("keine neue Reihenfolge nach 128 Versuchen erzeugt")
}

func randomSeed() (int64, error) {
	var data [8]byte
	if _, err := cryptorand.Read(data[:]); err != nil {
		return 0, fmt.Errorf("Zufalls-Seed erzeugen: %w", err)
	}
	return int64(binary.LittleEndian.Uint64(data[:])), nil
}

func (e *Exercise) Seed() int64 {
	return e.seed
}

func (e *Exercise) SelectedIDs() []string {
	return slices.Clone(e.selectedIDs)
}

func (e *Exercise) Order() []string {
	return slices.Clone(e.order)
}

// Fillers returns the letter groups between consecutive IDs in Order.
func (e *Exercise) Fillers() []string {
	return slices.Clone(e.fillers)
}
