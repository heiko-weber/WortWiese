package selection

import (
	"fmt"

	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

type Selection struct {
	order    []string
	known    map[string]struct{}
	selected map[string]struct{}
}

func New(entries []vocabulary.Entry) (*Selection, error) {
	s := &Selection{
		order:    make([]string, 0, len(entries)),
		known:    make(map[string]struct{}, len(entries)),
		selected: make(map[string]struct{}),
	}
	for _, entry := range entries {
		if entry.ID == "" {
			return nil, fmt.Errorf("Wortlisteneintrag ohne ID")
		}
		if _, exists := s.known[entry.ID]; exists {
			return nil, fmt.Errorf("doppelte Wortlisten-ID %q", entry.ID)
		}
		s.known[entry.ID] = struct{}{}
		s.order = append(s.order, entry.ID)
	}
	return s, nil
}

func (s *Selection) Set(ids []string, selected bool) error {
	for _, id := range ids {
		if _, ok := s.known[id]; !ok {
			return fmt.Errorf("unbekannte Wortlisten-ID %q", id)
		}
	}
	for _, id := range ids {
		if selected {
			s.selected[id] = struct{}{}
		} else {
			delete(s.selected, id)
		}
	}
	return nil
}

func (s *Selection) SelectAll() {
	for _, id := range s.order {
		s.selected[id] = struct{}{}
	}
}

func (s *Selection) Clear() {
	clear(s.selected)
}

func (s *Selection) Contains(id string) bool {
	_, ok := s.selected[id]
	return ok
}

func (s *Selection) Count() int {
	return len(s.selected)
}

// IDs returns selected IDs in vocabulary order, independent of display order.
func (s *Selection) IDs() []string {
	ids := make([]string, 0, len(s.selected))
	for _, id := range s.order {
		if s.Contains(id) {
			ids = append(ids, id)
		}
	}
	return ids
}
