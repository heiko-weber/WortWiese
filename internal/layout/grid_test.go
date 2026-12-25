package layout

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func TestGridPlacementAndPageBounds(t *testing.T) {
	font, err := LoadFont(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	entries := []vocabulary.Entry{
		{ID: "a", Word: "Haus"}, {ID: "b", Word: "Äpfel"},
		{ID: "c", Word: "Straße"}, {ID: "d", Word: "Katze"},
	}
	for _, landscape := range []bool{false, true} {
		for _, size := range []string{"normal", "wide", "extra_wide"} {
			for _, show := range []bool{false, true} {
				t.Run(fmt.Sprintf("%v/%s/list=%v", landscape, size, show), func(t *testing.T) {
					settings := DefaultSettings()
					settings.Landscape = landscape
					settings.HeaderText = "Name"
					settings.HeaderHeightMM = 20
					doc, err := ArrangeGrid(entries, settings, font, 42, "upper", size, show)
					if err != nil {
						t.Fatal(err)
					}
					again, err := ArrangeGrid(entries, settings, font, 42, "upper", size, show)
					if err != nil || !reflect.DeepEqual(doc, again) {
						t.Fatalf("same seed should reproduce the grid: %v", err)
					}
					page := doc.Pages[0]
					grid := page.Grid
					if grid == nil || grid.YMM+float64(grid.Rows)*grid.CellMM > doc.HeightMM/2-settings.MarginMM+1e-8 {
						t.Fatalf("grid is outside the upper half: %+v", grid)
					}
					found := make(map[string]bool)
					for i, line := range page.Lines {
						var text strings.Builder
						for col, word := range line.Words {
							if word.BaselineMM+word.Metrics.DescentMM > doc.HeightMM/2-settings.MarginMM+1e-8 {
								t.Fatalf("text below upper half: %+v", word)
							}
							if i < grid.Rows {
								left := grid.XMM + float64(col)*grid.CellMM
								top := grid.YMM + float64(i)*grid.CellMM
								if word.XMM+word.Metrics.LeftMM < left || word.XMM+word.Metrics.RightMM > left+grid.CellMM ||
									word.BaselineMM-word.Metrics.AscentMM < top || word.BaselineMM+word.Metrics.DescentMM > top+grid.CellMM {
									t.Fatalf("letter outside its cell: %+v", word)
								}
								text.WriteString(word.Text)
							} else {
								found[word.ID] = true
							}
						}
						if i < grid.Rows {
							for _, entry := range entries {
								if strings.Contains(text.String(), entry.Word) {
									found["grid:"+entry.ID] = true
								}
							}
						}
					}
					for _, entry := range entries {
						if !found["grid:"+entry.ID] || found[entry.ID] != show {
							t.Fatalf("word %q missing from grid or unexpected in list: %v", entry.Word, found)
						}
					}
				})
			}
		}
	}
}

func TestGridRejectsUnplaceableWords(t *testing.T) {
	font, err := LoadFont(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	settings := DefaultSettings()
	for _, tc := range []struct {
		word, size, want string
	}{
		{"die Zeit", "normal", "einzelne Wörter"},
		{strings.Repeat("a", 30), "normal", "zu lang"},
		{"Haus", "invalid", "Kästchengröße"},
	} {
		_, err := ArrangeGrid([]vocabulary.Entry{{ID: "a", Word: tc.word}}, settings, font, 42, "lower", tc.size, false)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: got %v, want %q", tc.word, err, tc.want)
		}
	}
	entries := make([]vocabulary.Entry, 100)
	for i := range entries {
		entries[i] = vocabulary.Entry{ID: fmt.Sprint(i), Word: "Beispielwort"}
	}
	if _, err := ArrangeGrid(entries, settings, font, 42, "lower", "normal", false); err == nil {
		t.Fatal("expected an error when the words do not fit")
	}
}
