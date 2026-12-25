package layout

import (
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func TestFilledSearchCompletesEveryLine(t *testing.T) {
	font, err := LoadFont(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	const lower = "abcdefghijklmnopqrstuvwxyz"
	const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for _, mode := range []struct{ name, alphabet string }{
		{"lower", lower}, {"upper", upper}, {"both", lower + upper},
	} {
		for _, landscape := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/landscape=%v", mode.name, landscape), func(t *testing.T) {
				entries := make([]vocabulary.Entry, 40)
				fillers := make([]string, len(entries)-1)
				for i := range entries {
					entries[i] = vocabulary.Entry{ID: fmt.Sprint(i), Word: "Haus"}
					if i > 0 {
						fillers[i-1] = "abc"
					}
				}
				settings := DefaultSettings()
				settings.Landscape = landscape
				doc, err := ArrangeFilledSearch(entries, fillers, settings, font, 42, mode.name)
				if err != nil {
					t.Fatal(err)
				}
				again, err := ArrangeFilledSearch(entries, fillers, settings, font, 42, mode.name)
				if err != nil || !reflect.DeepEqual(doc, again) {
					t.Fatalf("same seed must give identical layout: %v", err)
				}
				narrowest := math.Inf(1)
				for _, letter := range mode.alphabet {
					metrics, err := font.Measure(string(letter), settings.FontSizePt)
					if err != nil {
						t.Fatal(err)
					}
					narrowest = math.Min(narrowest, measuredWidth(metrics))
				}
				index := 0
				for _, line := range doc.Pages[0].Lines {
					last := line.Words[len(line.Words)-1]
					right := last.XMM + math.Max(last.Metrics.AdvanceMM, last.Metrics.RightMM)
					gap := doc.WidthMM - settings.MarginMM - right
					if gap < -1e-8 || gap > narrowest+0.3 {
						t.Fatalf("line is not filled to within one narrow letter: %v mm", gap)
					}
					for _, word := range line.Words {
						if word.ID != entries[index].ID || strings.Count(word.Text, entries[index].Word) != 1 {
							t.Fatalf("entry %d lost or reordered: %+v", index, word)
						}
						filler := strings.Replace(word.Text, entries[index].Word, "", 1)
						if strings.Trim(filler, mode.alphabet) != "" {
							t.Fatalf("invalid filler %q for %s", filler, mode.name)
						}
						index++
					}
				}
				if index != len(entries) || len(doc.Pages[0].Lines) < 2 {
					t.Fatalf("got %d entries on %d lines", index, len(doc.Pages[0].Lines))
				}
			})
		}
	}
}

func TestFilledSearchCompletesSingleWord(t *testing.T) {
	font, err := LoadFont(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := ArrangeFilledSearch([]vocabulary.Entry{{ID: "a", Word: "Haus"}}, nil, DefaultSettings(), font, 42, "upper")
	if err != nil {
		t.Fatal(err)
	}
	word := doc.Pages[0].Lines[0].Words[0]
	if !strings.HasPrefix(word.Text, "Haus") || len(word.Text) <= len("Haus") ||
		strings.TrimPrefix(word.Text, "Haus") != strings.ToUpper(strings.TrimPrefix(word.Text, "Haus")) {
		t.Fatalf("single-word line not filled with uppercase letters: %q", word.Text)
	}
	right := word.XMM + math.Max(word.Metrics.AdvanceMM, word.Metrics.RightMM)
	if gap := doc.WidthMM - doc.MarginMM - right; gap < 0 || gap > 2 {
		t.Fatalf("single-word line not filled: %v mm", gap)
	}
}

func TestFilledSearchRejectsInvalidLetterCase(t *testing.T) {
	_, err := ArrangeFilledSearch([]vocabulary.Entry{{ID: "a", Word: "Haus"}}, nil, DefaultSettings(), testMeasurer{}, 42, "none")
	if err == nil {
		t.Fatal("expected invalid letter case error")
	}
}

func TestFilledSearchWordList(t *testing.T) {
	font, err := LoadFont(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	entries := []vocabulary.Entry{
		{ID: "a", Word: "Haus"}, {ID: "b", Word: "Äpfel"},
		{ID: "c", Word: "Straße"}, {ID: "d", Word: "Baum"},
		{ID: "e", Word: "Katze"}, {ID: "f", Word: "Schule"},
		{ID: "g", Word: "Mutter"}, {ID: "h", Word: "Vater"},
	}
	fillers := []string{"abc", "abc", "abc", "abc", "abc", "abc", "abc"}
	for _, landscape := range []bool{false, true} {
		for _, spacing := range []float64{0, 2 * 25.4 / 72} {
			t.Run(fmt.Sprintf("landscape=%v/spacing=%v", landscape, spacing), func(t *testing.T) {
				settings := DefaultSettings()
				settings.Landscape = landscape
				settings.LetterSpacingMM = spacing
				doc, err := ArrangeFilledSearch(entries, fillers, settings, font, 42, "lower")
				if err != nil {
					t.Fatal(err)
				}
				withList, err := AppendSearchWordList(doc, entries, settings, font)
				if err != nil {
					t.Fatal(err)
				}
				searchLines := len(doc.Pages[0].Lines)
				if !reflect.DeepEqual(doc.Pages[0].Lines, withList.Pages[0].Lines[:searchLines]) {
					t.Fatal("adding the word list changed the search lines")
				}
				lastSearch := doc.Pages[0].Lines[searchLines-1]
				bottom := 0.0
				for _, word := range lastSearch.Words {
					bottom = math.Max(bottom, word.BaselineMM+word.Metrics.DescentMM)
				}
				seen := make(map[string]string)
				for _, line := range withList.Pages[0].Lines[searchLines:] {
					for _, word := range line.Words {
						if word.BaselineMM-word.Metrics.AscentMM < bottom+4-1e-8 ||
							word.BaselineMM+word.Metrics.DescentMM > doc.HeightMM-doc.MarginMM+1e-8 {
							t.Fatalf("word list overlaps search or page margin: %+v", word)
						}
						metrics, err := font.MeasureSpaced(word.Text, settings.FontSizePt, spacing)
						if err != nil || metrics != word.Metrics {
							t.Fatalf("incorrect word list metrics: %v", err)
						}
						seen[word.ID] = word.Text
					}
				}
				for _, entry := range entries {
					if seen[entry.ID] != entry.Word {
						t.Errorf("missing list entry %q: %v", entry.Word, seen)
					}
				}
			})
		}
	}
}

func TestFilledSearchWordListOverflow(t *testing.T) {
	font, err := LoadFont(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	settings := DefaultSettings()
	entries := []vocabulary.Entry{{ID: "a", Word: "Haus"}}
	doc, err := ArrangeFilledSearch(entries, nil, settings, font, 42, "lower")
	if err != nil {
		t.Fatal(err)
	}
	for i := range doc.Pages[0].Lines[0].Words {
		word := &doc.Pages[0].Lines[0].Words[i]
		word.BaselineMM = doc.HeightMM - doc.MarginMM - word.Metrics.DescentMM
	}
	if _, err := AppendSearchWordList(doc, entries, settings, font); err == nil || !strings.Contains(err.Error(), "weniger Wörter") {
		t.Fatalf("expected clear page overflow error, got %v", err)
	}
}

func TestFilledSearchLetterSpacing(t *testing.T) {
	font, err := LoadFont(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	entries := make([]vocabulary.Entry, 35)
	fillers := make([]string, len(entries)-1)
	for i := range entries {
		entries[i] = vocabulary.Entry{ID: fmt.Sprint(i), Word: "Haus"}
		if i > 0 {
			fillers[i-1] = "abc"
		}
	}
	for _, spacing := range []float64{-0.5 * 25.4 / 72, 0, 25.4 / 72, 2 * 25.4 / 72} {
		t.Run(fmt.Sprint(spacing), func(t *testing.T) {
			settings := DefaultSettings()
			settings.HeaderText = "Name"
			settings.HeaderHeightMM = 12
			settings.LetterSpacingMM = spacing
			doc, err := ArrangeFilledSearch(entries, fillers, settings, font, 42, "both")
			if err != nil {
				t.Fatal(err)
			}
			if len(doc.Pages) != 1 || len(doc.Pages[0].Lines) < 2 {
				t.Fatalf("expected multiple lines on one page: %+v", doc.Pages)
			}
			header, err := font.Measure("Name", settings.FontSizePt)
			if err != nil || doc.Header.Metrics != header {
				t.Fatalf("header spacing changed: %v", err)
			}
			for _, line := range doc.Pages[0].Lines {
				var used float64
				for i, word := range line.Words {
					if i > 0 {
						prev := line.Words[i-1]
						previousRight := prev.XMM + math.Max(prev.Metrics.AdvanceMM, prev.Metrics.RightMM)
						left := word.XMM + math.Min(0, word.Metrics.LeftMM)
						if math.Abs(left-previousRight-spacing) > 1e-8 {
							t.Fatalf("spacing between text segments is %v, want %v", left-previousRight, spacing)
						}
						used += spacing
					}
					used += measuredWidth(word.Metrics)
					if word.XMM+word.Metrics.LeftMM < doc.MarginMM-1e-9 ||
						word.XMM+word.Metrics.RightMM > doc.WidthMM-doc.MarginMM+1e-9 {
						t.Fatalf("text outside margins: %+v", word)
					}
				}
				available := doc.WidthMM - 2*doc.MarginMM
				for index, word := range line.Words {
					if len(line.Words) > 1 && index == 0 {
						continue
					}
					for _, letter := range "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ" {
						text := string(letter) + word.Text
						if len(line.Words) == 1 {
							text = word.Text + string(letter)
						}
						metrics, err := font.MeasureSpaced(text, settings.FontSizePt, spacing)
						if err != nil {
							t.Fatal(err)
						}
						next := used - measuredWidth(word.Metrics) + measuredWidth(metrics)
						if next > used+1e-9 && next <= available {
							t.Fatalf("line still has room for %q, spacing %v", string(letter), spacing)
						}
					}
				}
			}
		})
	}
}
