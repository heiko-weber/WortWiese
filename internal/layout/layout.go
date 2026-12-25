package layout

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

type Settings struct {
	Landscape          bool
	MarginMM           float64
	HeaderHeightMM     float64
	HeaderText         string
	FontSizePt         float64
	WordSpacingMM      float64
	LetterSpacingMM    float64
	LineSpacingMM      float64
	GuidelineOffsetsMM []float64
	segmentSpacingMM   float64
}

func DefaultSettings() Settings {
	return Settings{MarginMM: 15, FontSizePt: 16, WordSpacingMM: 12, LineSpacingMM: 18}
}

type Word struct {
	ID         string
	Text       string
	XMM        float64
	BaselineMM float64
	Metrics    TextMetrics
}

type Line struct {
	Words        []Word
	GuidelinesMM []float64
}

type Page struct {
	Lines []Line
	Grid  *Grid
}

type Grid struct {
	XMM, YMM, CellMM float64
	Columns, Rows    int
}

type Document struct {
	WidthMM         float64
	HeightMM        float64
	MarginMM        float64
	FontSizePt      float64
	LetterSpacingMM float64
	Header          *Word
	Pages           []Page
}

type measuredWord struct {
	entry   vocabulary.Entry
	metrics TextMetrics
	x       float64
}

type measuredLine struct {
	words   []measuredWord
	width   float64
	ascent  float64
	descent float64
}

// ArrangeSearch places each filler immediately before the following entry on one page.
func ArrangeSearch(entries []vocabulary.Entry, fillers []string, settings Settings, measurer Measurer) (Document, error) {
	return arrangeSearch(entries, fillers, settings, measurer, "abcdefghijklmnopqrstuvwxyz")
}

func arrangeSearch(entries []vocabulary.Entry, fillers []string, settings Settings, measurer Measurer, alphabet string) (Document, error) {
	if len(entries) == 0 || len(fillers) != len(entries)-1 {
		return Document{}, fmt.Errorf("Anzahl der Füllbuchstabengruppen passt nicht zur Wortauswahl")
	}
	for _, entry := range entries {
		if strings.TrimSpace(entry.Word) == "" {
			return Document{}, fmt.Errorf("Wortlisteneintrag mit leerer ID oder leerem Wort")
		}
	}
	combined := slices.Clone(entries)
	for i, filler := range fillers {
		if len(filler) < 1 || len(filler) > 9 || strings.Trim(filler, alphabet) != "" {
			return Document{}, fmt.Errorf("ungültige Füllbuchstabengruppe %d", i+1)
		}
		combined[i+1].Word = filler + combined[i+1].Word
	}
	settings.WordSpacingMM = 0
	settings.segmentSpacingMM = settings.LetterSpacingMM
	doc, err := Arrange(combined, settings, measurer)
	if err != nil {
		return Document{}, err
	}
	if len(doc.Pages) > 1 {
		return Document{}, fmt.Errorf("die Wörter passen nicht auf eine Seite; bitte weniger Wörter auswählen")
	}
	return doc, nil
}

// Arrange receives words in their final order; coordinates are in millimeters
// from the top-left corner, and word positions refer to the font baseline.
func Arrange(entries []vocabulary.Entry, settings Settings, measurer Measurer) (Document, error) {
	if len(entries) == 0 {
		return Document{}, fmt.Errorf("keine Wörter für das Layout")
	}
	if measurer == nil {
		return Document{}, fmt.Errorf("keine Schriftmetriken angegeben")
	}
	width, height := 210.0, 297.0
	if settings.Landscape {
		width, height = height, width
	}
	if err := validateSettings(settings, width, height); err != nil {
		return Document{}, err
	}

	usableWidth := width - 2*settings.MarginMM
	lines := make([]measuredLine, 0)
	current := measuredLine{}
	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		if entry.ID == "" || strings.TrimSpace(entry.Word) == "" {
			return Document{}, fmt.Errorf("Wortlisteneintrag mit leerer ID oder leerem Wort")
		}
		if _, ok := seen[entry.ID]; ok {
			return Document{}, fmt.Errorf("doppelte Eintrags-ID %q", entry.ID)
		}
		seen[entry.ID] = struct{}{}
		metrics, err := measureSpaced(measurer, entry.Word, settings.FontSizePt, settings.LetterSpacingMM)
		if err != nil {
			return Document{}, fmt.Errorf("Wort %q (ID %q): %w", entry.Word, entry.ID, err)
		}
		if !validMetrics(metrics) {
			return Document{}, fmt.Errorf("ungültige Schriftmetriken für Wort %q (ID %q)", entry.Word, entry.ID)
		}
		left := math.Min(0, metrics.LeftMM)
		right := math.Max(metrics.AdvanceMM, metrics.RightMM)
		wordWidth := right - left
		if wordWidth > usableWidth {
			return Document{}, fmt.Errorf("Wort %q (ID %q) ist für den Satzspiegel zu breit", entry.Word, entry.ID)
		}
		gap := settings.WordSpacingMM + settings.segmentSpacingMM
		if len(current.words) > 0 && current.width+gap+wordWidth > usableWidth {
			lines = append(lines, current)
			current = measuredLine{}
		}
		if len(current.words) > 0 {
			current.width += gap
		}
		current.words = append(current.words, measuredWord{entry: entry, metrics: metrics, x: current.width - left})
		current.width += wordWidth
		current.ascent = math.Max(current.ascent, metrics.AscentMM)
		current.descent = math.Max(current.descent, metrics.DescentMM)
	}
	lines = append(lines, current)

	doc := Document{WidthMM: width, HeightMM: height, MarginMM: settings.MarginMM, FontSizePt: settings.FontSizePt, LetterSpacingMM: settings.LetterSpacingMM}
	if settings.HeaderText != "" {
		header, err := measurer.Measure(settings.HeaderText, settings.FontSizePt)
		if err != nil {
			return Document{}, fmt.Errorf("Kopfzeile: %w", err)
		}
		if !validMetrics(header) {
			return Document{}, fmt.Errorf("ungültige Schriftmetriken für die Kopfzeile")
		}
		left := math.Min(0, header.LeftMM)
		right := math.Max(header.AdvanceMM, header.RightMM)
		if right-left > usableWidth || header.AscentMM+header.DescentMM > settings.HeaderHeightMM {
			return Document{}, fmt.Errorf("Kopfzeile passt nicht in den reservierten Bereich")
		}
		doc.Header = &Word{
			Text: settings.HeaderText, XMM: settings.MarginMM - left,
			BaselineMM: settings.MarginMM + header.AscentMM, Metrics: header,
		}
	}
	top := settings.MarginMM + settings.HeaderHeightMM
	bottom := height - settings.MarginMM
	var lastBaseline, lastBottom float64
	for _, measured := range lines {
		for _, offset := range settings.GuidelineOffsetsMM {
			measured.ascent = math.Max(measured.ascent, -offset+0.05)
			measured.descent = math.Max(measured.descent, offset+0.05)
		}
		if top+measured.ascent+measured.descent > bottom {
			return Document{}, fmt.Errorf("Textzeile passt nicht in den verfügbaren Seitenbereich")
		}
		baseline := top + measured.ascent
		if len(doc.Pages) > 0 {
			baseline = math.Max(lastBaseline+settings.LineSpacingMM, lastBottom+measured.ascent)
		}
		if len(doc.Pages) == 0 || baseline+measured.descent > bottom {
			doc.Pages = append(doc.Pages, Page{})
			baseline = top + measured.ascent
		}
		line := Line{Words: make([]Word, 0, len(measured.words))}
		for _, word := range measured.words {
			line.Words = append(line.Words, Word{
				ID: word.entry.ID, Text: word.entry.Word, XMM: settings.MarginMM + word.x,
				BaselineMM: baseline, Metrics: word.metrics,
			})
		}
		for _, offset := range settings.GuidelineOffsetsMM {
			line.GuidelinesMM = append(line.GuidelinesMM, baseline+offset)
		}
		page := &doc.Pages[len(doc.Pages)-1]
		page.Lines = append(page.Lines, line)
		lastBaseline, lastBottom = baseline, baseline+measured.descent
	}
	return doc, nil
}

func validateSettings(s Settings, width, height float64) error {
	values := []float64{s.MarginMM, s.HeaderHeightMM, s.FontSizePt, s.WordSpacingMM, s.LetterSpacingMM, s.segmentSpacingMM, s.LineSpacingMM}
	values = append(values, s.GuidelineOffsetsMM...)
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("Layouteinstellungen müssen endliche Zahlen sein")
		}
	}
	if s.MarginMM < 0 || s.HeaderHeightMM < 0 || s.FontSizePt <= 0 ||
		s.WordSpacingMM < 0 || s.LineSpacingMM <= 0 ||
		2*s.MarginMM >= width || 2*s.MarginMM+s.HeaderHeightMM >= height {
		return fmt.Errorf("ungültige Seitengröße, Ränder, Abstände oder Schriftgröße")
	}
	return nil
}

func validMetrics(m TextMetrics) bool {
	values := []float64{m.AdvanceMM, m.LeftMM, m.RightMM, m.AscentMM, m.DescentMM}
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return m.AdvanceMM >= 0 && m.RightMM > m.LeftMM && m.AscentMM >= 0 && m.DescentMM >= 0
}
