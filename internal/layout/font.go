package layout

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

type TextMetrics struct {
	AdvanceMM float64
	LeftMM    float64
	RightMM   float64
	AscentMM  float64
	DescentMM float64
}

type Measurer interface {
	Measure(text string, sizePt float64) (TextMetrics, error)
}

type FontMetrics struct {
	font *sfnt.Font
}

func LoadFont(path string) (*FontMetrics, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Schriftdatei %q: %w", path, err)
	}
	metrics, err := ParseFont(data)
	if err != nil {
		return nil, fmt.Errorf("Schriftdatei %q: %w", path, err)
	}
	return metrics, nil
}

func ParseFont(data []byte) (*FontMetrics, error) {
	f, err := sfnt.Parse(slices.Clone(data))
	if err != nil {
		return nil, fmt.Errorf("Schrift konnte nicht gelesen werden: %w", err)
	}
	return &FontMetrics{font: f}, nil
}

func (m *FontMetrics) PostScriptName() (string, error) {
	if m == nil || m.font == nil {
		return "", fmt.Errorf("keine Schrift geladen")
	}
	name, err := m.font.Name(nil, sfnt.NameIDPostScript)
	if err != nil {
		return "", fmt.Errorf("PostScript-Schriftname lesen: %w", err)
	}
	if name == "" {
		return "", fmt.Errorf("PostScript-Schriftname fehlt")
	}
	return name, nil
}

func (m *FontMetrics) Measure(text string, sizePt float64) (TextMetrics, error) {
	return m.MeasureSpaced(text, sizePt, 0)
}

func (m *FontMetrics) MeasureSpaced(text string, sizePt, spacingMM float64) (TextMetrics, error) {
	if m == nil || m.font == nil {
		return TextMetrics{}, fmt.Errorf("keine Schrift geladen")
	}
	if !utf8.ValidString(text) || strings.TrimSpace(text) == "" {
		return TextMetrics{}, fmt.Errorf("Text ist leer oder kein gültiges UTF-8")
	}
	if math.IsNaN(sizePt) || math.IsInf(sizePt, 0) || sizePt <= 0 {
		return TextMetrics{}, fmt.Errorf("ungültige Schriftgröße")
	}
	if math.IsNaN(spacingMM) || math.IsInf(spacingMM, 0) {
		return TextMetrics{}, fmt.Errorf("ungültiger Buchstabenabstand")
	}

	const ppem = fixed.Int26_6(64 * 64)
	scale := sizePt * 25.4 / 72 / float64(ppem)
	var buffer sfnt.Buffer
	var pen float64
	var bounds TextMetrics
	hasInk := false
	for i, r := range text {
		if i > 0 {
			pen += spacingMM
		}
		index, err := m.font.GlyphIndex(&buffer, r)
		if err != nil {
			return TextMetrics{}, fmt.Errorf("Glyphe %q: %w", r, err)
		}
		if index == 0 {
			return TextMetrics{}, fmt.Errorf("Schrift enthält keine Glyphe für %q", r)
		}
		glyph, advance, err := m.font.GlyphBounds(&buffer, index, ppem, font.HintingNone)
		if err != nil {
			return TextMetrics{}, fmt.Errorf("Metriken für %q: %w", r, err)
		}
		if !glyph.Empty() {
			left := pen + float64(glyph.Min.X)*scale
			right := pen + float64(glyph.Max.X)*scale
			ascent := -float64(glyph.Min.Y) * scale
			descent := float64(glyph.Max.Y) * scale
			if !hasInk {
				bounds.LeftMM, bounds.RightMM = left, right
				hasInk = true
			} else {
				bounds.LeftMM = math.Min(bounds.LeftMM, left)
				bounds.RightMM = math.Max(bounds.RightMM, right)
			}
			bounds.AscentMM = math.Max(bounds.AscentMM, ascent)
			bounds.DescentMM = math.Max(bounds.DescentMM, descent)
		}
		pen += float64(advance) * scale
	}
	if !hasInk {
		return TextMetrics{}, fmt.Errorf("Text enthält keine sichtbaren Glyphen")
	}
	bounds.AdvanceMM = pen
	// Reserve space for font-metric and PDF glyph-width/coordinate rounding.
	padding := (2+float64(utf8.RuneCountInString(text)))*scale +
		float64(utf8.RuneCountInString(text))*sizePt*25.4/(72*1000) + 0.005*25.4/72
	bounds.LeftMM -= padding
	bounds.RightMM += padding
	bounds.AscentMM += padding
	bounds.DescentMM += padding
	if !validMetrics(bounds) {
		return TextMetrics{}, fmt.Errorf("ungültige Schriftmetriken")
	}
	return bounds, nil
}

func measureSpaced(measurer Measurer, text string, sizePt, spacingMM float64) (TextMetrics, error) {
	if spacingMM == 0 {
		return measurer.Measure(text, sizePt)
	}
	spaced, ok := measurer.(interface {
		MeasureSpaced(string, float64, float64) (TextMetrics, error)
	})
	if !ok {
		return TextMetrics{}, fmt.Errorf("Schriftmetriken unterstützen keinen Buchstabenabstand")
	}
	return spaced.MeasureSpaced(text, sizePt, spacingMM)
}
