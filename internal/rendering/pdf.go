package rendering

import (
	"fmt"
	"math"

	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/signintech/gopdf"
)

func PDF(doc layout.Document, fontData []byte) ([]byte, error) {
	if (doc.WidthMM != 210 || doc.HeightMM != 297) && (doc.WidthMM != 297 || doc.HeightMM != 210) {
		return nil, fmt.Errorf("ungültiges A4-Format")
	}
	if len(doc.Pages) == 0 || !finite(doc.MarginMM) || doc.MarginMM < 0 ||
		2*doc.MarginMM >= math.Min(doc.WidthMM, doc.HeightMM) ||
		!finite(doc.FontSizePt) || doc.FontSizePt <= 0 {
		return nil, fmt.Errorf("ungültige Dokumenteinstellungen")
	}
	if math.Abs(doc.FontSizePt*1000-math.Round(doc.FontSizePt*1000)) > 1e-8 {
		return nil, fmt.Errorf("PDF-Schriftgröße unterstützt höchstens drei Nachkommastellen")
	}
	spacingPt := doc.LetterSpacingMM * 72 / 25.4
	if !finite(spacingPt) || math.Abs(spacingPt*1000-math.Round(spacingPt*1000)) > 1e-8 {
		return nil, fmt.Errorf("ungültiger PDF-Buchstabenabstand")
	}
	pdf, metrics, fontName, missingGlyph, err := newPDF(doc.WidthMM, doc.HeightMM, fontData)
	if err != nil {
		return nil, err
	}
	if err := pdf.SetFont(fontName, "", doc.FontSizePt); err != nil {
		return nil, fmt.Errorf("PDF-Schrift setzen: %w", err)
	}
	for pageIndex, page := range doc.Pages {
		if len(page.Lines) == 0 {
			return nil, fmt.Errorf("Seite %d enthält keine Textzeilen", pageIndex+1)
		}
		pdf.AddPage()
		if doc.Header != nil {
			if err := drawWord(pdf, doc, *doc.Header, metrics, missingGlyph, 0); err != nil {
				return nil, fmt.Errorf("Kopfzeile auf Seite %d: %w", pageIndex+1, err)
			}
		}
		pdf.SetLineWidth(0.1)
		if grid := page.Grid; grid != nil {
			right := grid.XMM + float64(grid.Columns)*grid.CellMM
			bottom := grid.YMM + float64(grid.Rows)*grid.CellMM
			if !finite(grid.XMM) || !finite(grid.YMM) || !finite(grid.CellMM) || grid.CellMM <= 0 ||
				grid.Columns < 1 || grid.Rows < 1 || grid.XMM < doc.MarginMM || grid.YMM < doc.MarginMM ||
				right > doc.WidthMM-doc.MarginMM || bottom > doc.HeightMM-doc.MarginMM {
				return nil, fmt.Errorf("Gitter außerhalb des Seitenbereichs")
			}
			for col := 0; col <= grid.Columns; col++ {
				x := grid.XMM + float64(col)*grid.CellMM
				pdf.Line(x, grid.YMM, x, bottom)
			}
			for row := 0; row <= grid.Rows; row++ {
				y := grid.YMM + float64(row)*grid.CellMM
				pdf.Line(grid.XMM, y, right, y)
			}
		}
		for _, line := range page.Lines {
			for _, y := range line.GuidelinesMM {
				if !finite(y) || y < doc.MarginMM || y > doc.HeightMM-doc.MarginMM {
					return nil, fmt.Errorf("Schreiblinie außerhalb des Seitenbereichs")
				}
				pdf.Line(doc.MarginMM+0.05, y, doc.WidthMM-doc.MarginMM-0.05, y)
			}
			for _, word := range line.Words {
				if err := drawWord(pdf, doc, word, metrics, missingGlyph, doc.LetterSpacingMM); err != nil {
					return nil, fmt.Errorf("Wort %q auf Seite %d: %w", word.Text, pageIndex+1, err)
				}
			}
		}
	}
	result, err := pdf.GetBytesPdfReturnErr()
	if err != nil {
		return nil, fmt.Errorf("PDF erstellen: %w", err)
	}
	return result, nil
}

func newPDF(width, height float64, fontData []byte) (*gopdf.GoPdf, *layout.FontMetrics, string, *rune, error) {
	metrics, err := layout.ParseFont(fontData)
	if err != nil {
		return nil, nil, "", nil, err
	}
	fontName, err := metrics.PostScriptName()
	if err != nil {
		return nil, nil, "", nil, err
	}
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{Unit: gopdf.UnitMM, PageSize: gopdf.Rect{W: width, H: height}})
	missingGlyph := new(rune)
	options := gopdf.TtfOption{
		OnGlyphNotFound:           func(r rune) { *missingGlyph = r },
		OnGlyphNotFoundSubstitute: func(rune) rune { return ' ' },
	}
	if err := pdf.AddTTFFontDataWithOption(fontName, fontData, options); err != nil {
		return nil, nil, "", nil, fmt.Errorf("PDF-Schrift einbetten: %w", err)
	}
	return pdf, metrics, fontName, missingGlyph, nil
}

func drawWord(pdf *gopdf.GoPdf, doc layout.Document, word layout.Word, font *layout.FontMetrics, missingGlyph *rune, spacingMM float64) error {
	metrics, err := font.MeasureSpaced(word.Text, doc.FontSizePt, spacingMM)
	if err != nil {
		return err
	}
	if metrics != word.Metrics {
		return fmt.Errorf("Schrift oder Schriftgröße stimmt nicht mit dem Layout überein")
	}
	const epsilon = 1e-9
	if !finite(word.XMM) || !finite(word.BaselineMM) ||
		word.XMM+metrics.LeftMM < doc.MarginMM-epsilon ||
		word.XMM+metrics.RightMM > doc.WidthMM-doc.MarginMM+epsilon ||
		word.BaselineMM-metrics.AscentMM < doc.MarginMM-epsilon ||
		word.BaselineMM+metrics.DescentMM > doc.HeightMM-doc.MarginMM+epsilon {
		return fmt.Errorf("Text liegt außerhalb des Seitenbereichs")
	}
	pdf.SetXY(word.XMM, word.BaselineMM)
	if err := pdf.SetCharSpacing(spacingMM); err != nil {
		return fmt.Errorf("Buchstabenabstand setzen: %w", err)
	}
	if err := pdf.Text(word.Text); err != nil {
		return fmt.Errorf("Text zeichnen: %w", err)
	}
	if *missingGlyph != 0 {
		return fmt.Errorf("PDF-Schrift enthält keine Glyphe für %q", *missingGlyph)
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
