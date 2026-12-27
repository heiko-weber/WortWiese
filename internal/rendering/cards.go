package rendering

import (
	"fmt"

	"github.com/heiko-weber/WortWiese/internal/cards"
	"github.com/heiko-weber/WortWiese/internal/layout"
)

func CardPDF(doc cards.Document, fontData []byte) ([]byte, error) {
	pdf, metrics, fontName, missingGlyph, err := newPDF(cards.PageWidth, cards.PageHeight, fontData)
	if err != nil {
		return nil, err
	}
	opts := doc.Options
	pdf.AddPage()
	pdf.SetLineWidth(opts.LineWidth)
	width := cards.PageWidth - 2*opts.Margin
	height := cards.PageHeight - 2*opts.Margin
	for col := 0; col <= opts.Columns; col++ {
		x := opts.Margin + float64(col)*width/float64(opts.Columns)
		pdf.Line(x, opts.Margin, x, opts.Margin+height)
	}
	for row := 0; row <= opts.Rows; row++ {
		y := opts.Margin + float64(row)*height/float64(opts.Rows)
		pdf.Line(opts.Margin, y, opts.Margin+width, y)
	}
	for _, word := range doc.Words {
		if err := pdf.SetFont(fontName, "", word.FontSize); err != nil {
			return nil, fmt.Errorf("PDF-Schrift setzen: %w", err)
		}
		bounds := layout.Document{WidthMM: cards.PageWidth, HeightMM: cards.PageHeight, MarginMM: opts.Margin, FontSizePt: word.FontSize}
		if err := drawWord(pdf, bounds, word.Word, metrics, missingGlyph, 0); err != nil {
			return nil, fmt.Errorf("Wort %q zeichnen: %w", word.Text, err)
		}
	}
	data, err := pdf.GetBytesPdfReturnErr()
	if err != nil {
		return nil, fmt.Errorf("PDF erstellen: %w", err)
	}
	return data, nil
}
