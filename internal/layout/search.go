package layout

import (
	"fmt"
	"math"
	"math/rand"
	"strings"

	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

// ArrangeFilledSearch fills each search line with deterministic random letters.
func ArrangeFilledSearch(entries []vocabulary.Entry, fillers []string, settings Settings, measurer Measurer, seed int64, letterCase string) (Document, error) {
	const lower = "abcdefghijklmnopqrstuvwxyz"
	const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	var alphabet string
	switch letterCase {
	case "lower":
		alphabet = lower
	case "upper":
		alphabet = upper
	case "both":
		alphabet = lower + upper
	default:
		return Document{}, fmt.Errorf("bitte Großbuchstaben, Kleinbuchstaben oder beide auswählen")
	}
	rng := rand.New(rand.NewSource(seed))
	initialFillers := make([]string, len(fillers))
	for i, filler := range fillers {
		if len(filler) < 1 || len(filler) > 9 || strings.Trim(filler, lower) != "" {
			return Document{}, fmt.Errorf("ungültige Füllbuchstabengruppe %d", i+1)
		}
		letters := make([]byte, len(filler))
		for j := range letters {
			letters[j] = alphabet[rng.Intn(len(alphabet))]
		}
		initialFillers[i] = string(letters)
	}
	settings.WordSpacingMM = 0
	settings.segmentSpacingMM = settings.LetterSpacingMM
	initial, err := arrangeSearch(entries, initialFillers, settings, measurer, alphabet)
	if err != nil {
		return Document{}, err
	}
	usableWidth := initial.WidthMM - 2*settings.MarginMM
	filled := make([]vocabulary.Entry, 0, len(entries))
	lineLengths := make([]int, 0, len(initial.Pages[0].Lines))
	for _, line := range initial.Pages[0].Lines {
		words := append([]Word(nil), line.Words...)
		var lineWidth float64
		for _, word := range words {
			lineWidth += measuredWidth(word.Metrics)
		}
		lineWidth += float64(len(words)-1) * settings.segmentSpacingMM
		firstSlot := 1
		if len(words) == 1 {
			firstSlot = 0
		}
		slot := firstSlot
		for added := 0; ; added++ {
			if added >= 10000 {
				return Document{}, fmt.Errorf("zu viele Füllbuchstaben für eine Zeile")
			}
			placed := false
			for checked := 0; checked < len(words)-firstSlot && !placed; checked++ {
				index := firstSlot + (slot-firstSlot+checked)%(len(words)-firstSlot)
				start := rng.Intn(len(alphabet))
				for i := 0; i < len(alphabet); i++ {
					letter := string(alphabet[(start+i)%len(alphabet)])
					text := letter + words[index].Text
					if firstSlot == 0 {
						text = words[index].Text + letter
					}
					metrics, err := measureSpaced(measurer, text, settings.FontSizePt, settings.LetterSpacingMM)
					if err != nil {
						return Document{}, fmt.Errorf("Füllbuchstaben messen: %w", err)
					}
					if !validMetrics(metrics) {
						return Document{}, fmt.Errorf("ungültige Schriftmetriken für Füllbuchstaben")
					}
					nextWidth := lineWidth - measuredWidth(words[index].Metrics) + measuredWidth(metrics)
					if nextWidth > lineWidth+1e-9 && nextWidth <= usableWidth {
						words[index].Text = text
						words[index].Metrics = metrics
						lineWidth = nextWidth
						slot = firstSlot + (index-firstSlot+1)%(len(words)-firstSlot)
						placed = true
						break
					}
				}
			}
			if !placed {
				break
			}
		}
		lineLengths = append(lineLengths, len(words))
		for _, word := range words {
			filled = append(filled, vocabulary.Entry{ID: word.ID, Word: word.Text})
		}
	}
	doc, err := Arrange(filled, settings, measurer)
	if err != nil {
		return Document{}, err
	}
	if len(doc.Pages) != 1 {
		return Document{}, fmt.Errorf("die Wörter passen nicht auf eine Seite; bitte weniger Wörter auswählen")
	}
	if len(doc.Pages[0].Lines) != len(lineLengths) {
		return Document{}, fmt.Errorf("gefüllte Zeilen konnten nicht unverändert angeordnet werden")
	}
	for i, line := range doc.Pages[0].Lines {
		if len(line.Words) != lineLengths[i] {
			return Document{}, fmt.Errorf("gefüllte Zeilen konnten nicht unverändert angeordnet werden")
		}
	}
	return doc, nil
}

// AppendSearchWordList adds the selected words below the filled search lines.
func AppendSearchWordList(doc Document, entries []vocabulary.Entry, settings Settings, measurer Measurer) (Document, error) {
	if len(doc.Pages) != 1 || len(doc.Pages[0].Lines) == 0 || doc.LetterSpacingMM != settings.LetterSpacingMM {
		return Document{}, fmt.Errorf("ungültiges Layout für die Suchwortliste")
	}
	settings.WordSpacingMM = 4
	settings.LineSpacingMM = 8
	settings.segmentSpacingMM = 0
	settings.GuidelineOffsetsMM = nil
	list, err := Arrange(entries, settings, measurer)
	if err != nil {
		return Document{}, err
	}
	if len(list.Pages) != 1 {
		return Document{}, fmt.Errorf("die Suchwortliste passt nicht auf die Seite; bitte weniger Wörter auswählen")
	}
	last := doc.Pages[0].Lines[len(doc.Pages[0].Lines)-1]
	bottom := 0.0
	for _, word := range last.Words {
		bottom = math.Max(bottom, word.BaselineMM+word.Metrics.DescentMM)
	}
	offset := bottom + 4 - (settings.MarginMM + settings.HeaderHeightMM)
	lines := list.Pages[0].Lines
	for _, line := range lines {
		for i := range line.Words {
			line.Words[i].BaselineMM += offset
			if line.Words[i].BaselineMM+line.Words[i].Metrics.DescentMM > doc.HeightMM-doc.MarginMM {
				return Document{}, fmt.Errorf("das Wortsuchblatt und die Suchwortliste passen nicht auf eine Seite; bitte weniger Wörter auswählen")
			}
		}
	}
	doc.Pages = append([]Page(nil), doc.Pages...)
	doc.Pages[0].Lines = append(append([]Line(nil), doc.Pages[0].Lines...), lines...)
	return doc, nil
}

func measuredWidth(metrics TextMetrics) float64 {
	return math.Max(metrics.AdvanceMM, metrics.RightMM) - math.Min(0, metrics.LeftMM)
}
