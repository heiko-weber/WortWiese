package layout

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"unicode"

	"github.com/heiko-weber/WortWiese/internal/vocabulary"
	"golang.org/x/text/unicode/norm"
)

// ArrangeGrid places each selected word horizontally and fills the remaining cells.
func ArrangeGrid(entries []vocabulary.Entry, settings Settings, measurer Measurer, seed int64, letterCase, size string, showWords bool) (Document, error) {
	cell := 10.0
	switch size {
	case "", "normal":
	case "wide":
		cell = 12
	case "extra_wide":
		cell = 14
	default:
		return Document{}, fmt.Errorf("ungültige Kästchengröße")
	}
	alphabet := "abcdefghijklmnopqrstuvwxyz"
	switch letterCase {
	case "lower":
	case "upper":
		alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	case "both":
		alphabet += "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	default:
		return Document{}, fmt.Errorf("ungültige Schreibweise der Füllbuchstaben")
	}
	if len(entries) == 0 || measurer == nil {
		return Document{}, fmt.Errorf("bitte mindestens ein Wort auswählen")
	}
	words := make([][]rune, len(entries))
	for i, entry := range entries {
		words[i] = []rune(norm.NFC.String(entry.Word))
		if len(words[i]) == 0 {
			return Document{}, fmt.Errorf("leerer Wortlisteneintrag")
		}
		for _, r := range words[i] {
			if !unicode.IsLetter(r) {
				return Document{}, fmt.Errorf("„%s“ enthält Leerzeichen oder andere Zeichen; im Wörtergitter sind nur einzelne Wörter aus Buchstaben möglich", entry.Word)
			}
		}
	}

	settings.LetterSpacingMM = 0
	settings.WordSpacingMM = 4
	settings.LineSpacingMM = 8
	settings.GuidelineOffsetsMM = nil
	listEntries := entries
	if !showWords {
		listEntries = []vocabulary.Entry{{ID: "grid-placeholder", Word: "A"}}
	}
	doc, err := Arrange(listEntries, settings, measurer)
	if err != nil {
		return Document{}, err
	}
	if len(doc.Pages) != 1 {
		return Document{}, fmt.Errorf("die Suchwortliste passt nicht auf die halbe Seite; bitte weniger Wörter auswählen")
	}
	top := settings.MarginMM + settings.HeaderHeightMM
	bottom := doc.HeightMM/2 - settings.MarginMM
	listHeight := 0.0
	list := doc.Pages[0].Lines
	if showWords {
		last := list[len(list)-1]
		for _, word := range last.Words {
			listHeight = math.Max(listHeight, word.BaselineMM+word.Metrics.DescentMM-top)
		}
		listHeight += 4
	}
	columns := int(math.Floor((doc.WidthMM - 2*settings.MarginMM) / cell))
	rows := int(math.Floor((bottom - top - listHeight) / cell))
	if columns < 1 || rows < 1 {
		return Document{}, fmt.Errorf("für das Gitter und die Suchwortliste ist auf der halben Seite nicht genug Platz")
	}
	letters := 0
	for i, word := range words {
		if len(word) > columns {
			return Document{}, fmt.Errorf("„%s“ ist zu lang für das Gitter; bitte kleinere Kästchen wählen", entries[i].Word)
		}
		letters += len(word)
	}
	if letters+max(0, len(words)-rows) > rows*columns {
		return Document{}, fmt.Errorf("die Wörter passen nicht in das Gitter; bitte weniger Wörter oder kleinere Kästchen wählen")
	}
	rng := rand.New(rand.NewSource(seed))
	order := make([]int, len(words))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return len(words[order[i]]) > len(words[order[j]]) })
	var cells [][]rune
	placed := false
	for attempt := 0; attempt < 64 && !placed; attempt++ {
		cells = make([][]rune, rows)
		for row := range cells {
			cells[row] = make([]rune, columns)
		}
		placed = true
		for _, index := range order {
			type position struct{ row, col int }
			var choices []position
			for row := range cells {
				for col := 0; col+len(words[index]) <= columns; col++ {
					start, end := max(0, col-1), min(columns, col+len(words[index])+1)
					free := true
					for x := start; x < end; x++ {
						if cells[row][x] != 0 {
							free = false
							break
						}
					}
					if free {
						choices = append(choices, position{row, col})
					}
				}
			}
			if len(choices) == 0 {
				placed = false
				break
			}
			pos := choices[rng.Intn(len(choices))]
			copy(cells[pos.row][pos.col:], words[index])
		}
	}
	if !placed {
		return Document{}, fmt.Errorf("die Wörter passen nicht in das Gitter; bitte weniger Wörter oder kleinere Kästchen wählen")
	}
	grid := &Grid{XMM: settings.MarginMM, YMM: top, CellMM: cell, Columns: columns, Rows: rows}
	lines := make([]Line, 0, rows+len(list))
	for row := range cells {
		line := Line{}
		for col := range cells[row] {
			if cells[row][col] == 0 {
				cells[row][col] = rune(alphabet[rng.Intn(len(alphabet))])
			}
			text := string(cells[row][col])
			metrics, err := measurer.Measure(text, settings.FontSizePt)
			if err != nil {
				return Document{}, fmt.Errorf("Buchstabe %q: %w", text, err)
			}
			if !validMetrics(metrics) || metrics.RightMM-metrics.LeftMM > cell-0.8 || metrics.AscentMM+metrics.DescentMM > cell-0.8 {
				return Document{}, fmt.Errorf("Buchstabe %q passt nicht in ein Kästchen; bitte größere Kästchen wählen", text)
			}
			line.Words = append(line.Words, Word{
				Text: text, Metrics: metrics,
				XMM:        grid.XMM + float64(col)*cell + (cell-metrics.RightMM-metrics.LeftMM)/2,
				BaselineMM: grid.YMM + float64(row)*cell + (cell+metrics.AscentMM-metrics.DescentMM)/2,
			})
		}
		lines = append(lines, line)
	}
	if showWords {
		offset := float64(rows)*cell + 4
		for _, line := range list {
			for i := range line.Words {
				line.Words[i].BaselineMM += offset
			}
			lines = append(lines, line)
		}
	}
	doc.Pages[0] = Page{Lines: lines, Grid: grid}
	return doc, nil
}
