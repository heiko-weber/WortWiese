package layout

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/exercises"
	"github.com/heiko-weber/WortWiese/internal/selection"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
	"golang.org/x/image/font/gofont/goregular"
)

type testMeasurer struct{}

func (testMeasurer) Measure(text string, _ float64) (TextMetrics, error) {
	if text == "Fehler" {
		return TextMetrics{}, fmt.Errorf("Messfehler")
	}
	if text == "Lang" {
		return TextMetrics{AdvanceMM: 200, LeftMM: 0, RightMM: 200, AscentMM: 5, DescentMM: 2}, nil
	}
	return TextMetrics{AdvanceMM: 8, LeftMM: -1, RightMM: 9, AscentMM: 5, DescentMM: 2}, nil
}

func TestArrangeOrderWrapPagesAndBounds(t *testing.T) {
	settings := DefaultSettings()
	settings.HeaderHeightMM = 240
	settings.WordSpacingMM = 4
	settings.GuidelineOffsetsMM = []float64{-6, 3}
	entries := make([]vocabulary.Entry, 40)
	for i := range entries {
		entries[i] = vocabulary.Entry{ID: fmt.Sprint(i), Word: fmt.Sprintf("Wort%d", i)}
	}
	doc, err := Arrange(entries, settings, testMeasurer{})
	if err != nil {
		t.Fatal(err)
	}
	if doc.WidthMM != 210 || doc.HeightMM != 297 || len(doc.Pages) < 2 {
		t.Fatalf("unexpected pages or size: %+v", doc)
	}
	index := 0
	for _, page := range doc.Pages {
		var previousBaseline float64
		for i, line := range page.Lines {
			baseline := line.Words[0].BaselineMM
			if i > 0 && baseline-previousBaseline < settings.LineSpacingMM {
				t.Fatal("lines overlap or do not advance top to bottom")
			}
			if line.GuidelinesMM[0] < settings.MarginMM+settings.HeaderHeightMM ||
				line.GuidelinesMM[1] > doc.HeightMM-settings.MarginMM {
				t.Fatalf("guidelines outside content area: %v", line.GuidelinesMM)
			}
			lastRight := settings.MarginMM
			for j, word := range line.Words {
				if word.ID != entries[index].ID || word.Text != entries[index].Word {
					t.Fatalf("entry %d out of order: %+v", index, word)
				}
				left := word.XMM + word.Metrics.LeftMM
				right := word.XMM + math.Max(word.Metrics.AdvanceMM, word.Metrics.RightMM)
				if left < settings.MarginMM || right > doc.WidthMM-settings.MarginMM ||
					baseline-word.Metrics.AscentMM < settings.MarginMM+settings.HeaderHeightMM ||
					baseline+word.Metrics.DescentMM > doc.HeightMM-settings.MarginMM {
					t.Fatalf("word outside content area: %+v", word)
				}
				if j > 0 && left-lastRight < settings.WordSpacingMM {
					t.Fatalf("word overlap: previous right %v, left %v", lastRight, left)
				}
				lastRight = right
				index++
			}
			previousBaseline = baseline
		}
	}
	if index != len(entries) {
		t.Fatalf("placed %d out of %d words", index, len(entries))
	}
	again, err := Arrange(entries, settings, testMeasurer{})
	if err != nil || !reflect.DeepEqual(doc, again) {
		t.Fatalf("layout is not deterministic: %v", err)
	}
}

func TestArrangeGeneratedOrderWithRealFont(t *testing.T) {
	entries := make([]vocabulary.Entry, 200)
	for i := range entries {
		entries[i] = vocabulary.Entry{ID: fmt.Sprint(i), Word: "Äpfel"}
	}
	selected, err := selection.New(entries)
	if err != nil {
		t.Fatal(err)
	}
	selected.SelectAll()
	exercise, err := exercises.Generate(selected, 42)
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]vocabulary.Entry, len(entries))
	for _, entry := range entries {
		byID[entry.ID] = entry
	}
	ordered := make([]vocabulary.Entry, 0, len(entries))
	for _, id := range exercise.Order() {
		ordered = append(ordered, byID[id])
	}
	fontMetrics, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Arrange(ordered, DefaultSettings(), fontMetrics)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Pages) < 2 {
		t.Fatalf("expected multiple pages, got %d", len(doc.Pages))
	}
	i := 0
	for _, page := range doc.Pages {
		for _, line := range page.Lines {
			for _, word := range line.Words {
				if word.ID != ordered[i].ID {
					t.Fatalf("entry %d: got ID %q, want %q", i, word.ID, ordered[i].ID)
				}
				i++
			}
		}
	}
	if i != len(ordered) {
		t.Fatalf("placed %d out of %d words", i, len(ordered))
	}
}

func TestArrangeSearchUsesFillerWithoutWordSpacing(t *testing.T) {
	font, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	entries := []vocabulary.Entry{{ID: "1", Word: "Haus"}, {ID: "2", Word: "Baum"}, {ID: "3", Word: "Katze"}}
	settings := DefaultSettings()
	settings.WordSpacingMM = 50
	doc, err := ArrangeSearch(entries, []string{"a", "abcdefghi"}, settings, font)
	if err != nil {
		t.Fatal(err)
	}
	if entries[1].Word != "Baum" {
		t.Fatal("input vocabulary was modified")
	}
	words := doc.Pages[0].Lines[0].Words
	if len(words) != 3 || words[0].Text != "Haus" || words[1].Text != "aBaum" || words[2].Text != "abcdefghiKatze" {
		t.Fatalf("unexpected search text: %+v", words)
	}
	for i := 1; i < len(words); i++ {
		gap := words[i].XMM - (words[i-1].XMM + words[i-1].Metrics.AdvanceMM)
		if gap > 1 {
			t.Fatalf("unexpected word spacing: %v mm", gap)
		}
	}
}

func TestArrangeSearchRejectsInvalidFillers(t *testing.T) {
	entries := []vocabulary.Entry{{ID: "a", Word: "Haus"}, {ID: "b", Word: "Baum"}}
	for _, fillers := range [][]string{nil, {""}, {"abcdefghij"}, {"a b"}, {"A"}} {
		if _, err := ArrangeSearch(entries, fillers, DefaultSettings(), testMeasurer{}); err == nil {
			t.Fatalf("expected error for %q", fillers)
		}
	}
}

func TestArrangeSearchRejectsEmptyOriginalWord(t *testing.T) {
	entries := []vocabulary.Entry{{ID: "a", Word: "Haus"}, {ID: "b", Word: " "}}
	if _, err := ArrangeSearch(entries, []string{"abc"}, DefaultSettings(), testMeasurer{}); err == nil {
		t.Fatal("expected error for empty original word")
	}
}

func TestArrangeSearchRejectsMoreThanOnePage(t *testing.T) {
	settings := DefaultSettings()
	settings.MarginMM = 95
	settings.HeaderHeightMM = 75
	entries := make([]vocabulary.Entry, 5)
	for i := range entries {
		entries[i] = vocabulary.Entry{ID: fmt.Sprint(i), Word: "Haus"}
	}
	fillers := []string{"a", "b", "c", "d"}
	doc, err := ArrangeSearch(entries[:4], fillers[:3], settings, testMeasurer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Pages) != 1 || len(doc.Pages[0].Lines) != 2 {
		t.Fatalf("expected one full page with two lines, got %+v", doc.Pages)
	}
	doc, err = ArrangeSearch(entries, fillers, settings, testMeasurer{})
	if err == nil || !strings.Contains(err.Error(), "weniger Wörter") || len(doc.Pages) != 0 {
		t.Fatalf("expected error and no document, got %+v, %v", doc, err)
	}
}

func TestArrangeSearchPreservesFillersAcrossLineBreaks(t *testing.T) {
	font, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	entries := make([]vocabulary.Entry, 80)
	fillers := make([]string, len(entries)-1)
	for i := range entries {
		entries[i] = vocabulary.Entry{ID: fmt.Sprint(i), Word: "Haus"}
		if i > 0 {
			fillers[i-1] = "xyz"
		}
	}
	doc, err := ArrangeSearch(entries, fillers, DefaultSettings(), font)
	if err != nil {
		t.Fatal(err)
	}
	index, lineCount := 0, 0
	for _, page := range doc.Pages {
		for _, line := range page.Lines {
			lineCount++
			for _, word := range line.Words {
				expected := "Haus"
				if index > 0 {
					expected = "xyzHaus"
				}
				if word.ID != entries[index].ID || word.Text != expected {
					t.Fatalf("entry %d: unexpected word %+v", index, word)
				}
				index++
			}
		}
	}
	if index != len(entries) || lineCount < 2 {
		t.Fatalf("placed %d words on %d lines", index, lineCount)
	}
}

func TestLandscapeAndLongWord(t *testing.T) {
	settings := DefaultSettings()
	settings.Landscape = true
	doc, err := Arrange([]vocabulary.Entry{{ID: "a", Word: "Lang"}}, settings, testMeasurer{})
	if err != nil {
		t.Fatal(err)
	}
	if doc.WidthMM != 297 || doc.HeightMM != 210 || len(doc.Pages) != 1 {
		t.Fatalf("unexpected landscape layout: %+v", doc)
	}
	settings.Landscape = false
	if _, err := Arrange([]vocabulary.Entry{{ID: "a", Word: "Lang"}}, settings, testMeasurer{}); err == nil || !strings.Contains(err.Error(), "zu breit") {
		t.Fatalf("expected overlong word error, got %v", err)
	}
}

func TestLineSpacingAvoidsOverlap(t *testing.T) {
	settings := DefaultSettings()
	settings.MarginMM = 95
	settings.LineSpacingMM = 1
	settings.GuidelineOffsetsMM = []float64{-6, 3}
	entries := []vocabulary.Entry{{ID: "a", Word: "A"}, {ID: "b", Word: "B"}}
	doc, err := Arrange(entries, settings, testMeasurer{})
	if err != nil {
		t.Fatal(err)
	}
	lines := doc.Pages[0].Lines
	if len(lines) != 2 || lines[1].GuidelinesMM[0] < lines[0].GuidelinesMM[1] {
		t.Fatalf("guideline rows overlap: %+v", lines)
	}
}

func TestArrangeRejectsInvalidInput(t *testing.T) {
	valid := []vocabulary.Entry{{ID: "a", Word: "A"}}
	tests := []struct {
		name     string
		entries  []vocabulary.Entry
		settings Settings
		measurer Measurer
	}{
		{"empty selection", nil, DefaultSettings(), testMeasurer{}},
		{"missing measurer", valid, DefaultSettings(), nil},
		{"duplicate ID", []vocabulary.Entry{{ID: "a", Word: "A"}, {ID: "a", Word: "B"}}, DefaultSettings(), testMeasurer{}},
		{"measurement error", []vocabulary.Entry{{ID: "a", Word: "Fehler"}}, DefaultSettings(), testMeasurer{}},
		{"no room", valid, Settings{MarginMM: 15, HeaderHeightMM: 270, FontSizePt: 16, LineSpacingMM: 18}, testMeasurer{}},
		{"invalid number", valid, Settings{MarginMM: math.NaN(), FontSizePt: 16, LineSpacingMM: 18}, testMeasurer{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Arrange(tt.entries, tt.settings, tt.measurer); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
