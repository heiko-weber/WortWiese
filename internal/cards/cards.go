package cards

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/heiko-weber/WortWiese/internal/layout"
	"golang.org/x/text/unicode/norm"
)

const (
	PageWidth  = 210.0
	PageHeight = 297.0
)

type Options struct {
	Columns     int
	Rows        int
	FontSize    float64
	MinFontSize float64
	Margin      float64
	LineWidth   float64
}

func DefaultOptions() Options {
	return Options{Columns: 4, Rows: 7, FontSize: 14, MinFontSize: 8, Margin: 5, LineWidth: 0.4}
}

type Word struct {
	layout.Word
	FontSize float64
}

type Document struct {
	Options Options
	Words   []Word
}

// ReadCSV follows wortkarten's format: the first field of each row is a word.
func ReadCSV(r io.Reader) ([]string, error) {
	buffered := bufio.NewReader(r)
	if prefix, _ := buffered.Peek(3); string(prefix) == "\ufeff" {
		if _, err := buffered.Discard(3); err != nil {
			return nil, fmt.Errorf("CSV lesen: %w", err)
		}
	}
	reader := csv.NewReader(buffered)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	var words []string
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("CSV lesen: %w", err)
		}
		word := strings.TrimSpace(record[0])
		if word == "" {
			continue
		}
		if !utf8.ValidString(word) {
			return nil, fmt.Errorf("die CSV enthält ungültiges UTF-8")
		}
		words = append(words, word)
		if len(words) > 900 {
			return nil, fmt.Errorf("höchstens 900 Wörter sind erlaubt")
		}
	}
	if len(words) == 0 {
		return nil, fmt.Errorf("die CSV enthält keine Wörter")
	}
	return words, nil
}

func Prepare(words []string, options Options, font layout.Measurer) (Document, error) {
	if font == nil || len(words) == 0 {
		return Document{}, fmt.Errorf("bitte mindestens ein Wort eingeben")
	}
	if options.Columns < 1 || options.Columns > 30 || options.Rows < 1 || options.Rows > 30 {
		return Document{}, fmt.Errorf("Spalten und Zeilen müssen zwischen 1 und 30 liegen")
	}
	for _, value := range []float64{options.FontSize, options.MinFontSize, options.Margin, options.LineWidth} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return Document{}, fmt.Errorf("die Einstellungen müssen endliche Zahlen sein")
		}
	}
	if options.FontSize < 1 || options.FontSize > 100 || options.MinFontSize < 1 ||
		options.MinFontSize > options.FontSize ||
		math.Abs(options.FontSize*1000-math.Round(options.FontSize*1000)) > 1e-8 ||
		math.Abs(options.MinFontSize*1000-math.Round(options.MinFontSize*1000)) > 1e-8 {
		return Document{}, fmt.Errorf("ungültige Schriftgröße oder Mindestschriftgröße (1 bis 100 pt, höchstens drei Nachkommastellen)")
	}
	if options.Margin < 0 || 2*options.Margin >= PageWidth || options.LineWidth <= 0 || options.LineWidth > 10 {
		return Document{}, fmt.Errorf("ungültiger Seitenrand oder ungültige Linienstärke")
	}
	capacity := options.Columns * options.Rows
	if len(words) > capacity {
		return Document{}, fmt.Errorf("die Eingabe enthält %d Wörter, das Raster %dx%d bietet jedoch nur %d Karten", len(words), options.Columns, options.Rows, capacity)
	}
	cellWidth := (PageWidth - 2*options.Margin) / float64(options.Columns)
	cellHeight := (PageHeight - 2*options.Margin) / float64(options.Rows)
	inset := 2 + options.LineWidth/2
	if cellWidth <= 2*inset || cellHeight <= 2*inset {
		return Document{}, fmt.Errorf("das Kartenraster bietet nicht genug Platz für den Text")
	}
	doc := Document{Options: options, Words: make([]Word, 0, len(words))}
	for index, original := range words {
		if !utf8.ValidString(original) {
			return Document{}, fmt.Errorf("Wort %d enthält ungültiges UTF-8", index+1)
		}
		word := norm.NFC.String(strings.TrimSpace(original))
		if word == "" || len(word) > 4096 {
			return Document{}, fmt.Errorf("Wort %d ist leer oder zu lang", index+1)
		}
		for _, r := range word {
			if unicode.IsControl(r) {
				return Document{}, fmt.Errorf("Wort %q enthält ein nicht unterstütztes Steuerzeichen", word)
			}
		}
		size := options.FontSize
		var metrics layout.TextMetrics
		for {
			var err error
			metrics, err = font.Measure(word, size)
			if err != nil {
				return Document{}, fmt.Errorf("Wort %q: %w", word, err)
			}
			if metrics.RightMM-metrics.LeftMM <= cellWidth-2*inset &&
				metrics.AscentMM+metrics.DescentMM <= cellHeight-2*inset {
				break
			}
			if size <= options.MinFontSize {
				return Document{}, fmt.Errorf("Wort %q passt auch mit %.3g pt nicht in die Karte", word, options.MinFontSize)
			}
			size = math.Max(size-0.5, options.MinFontSize)
		}
		x := options.Margin + float64(index%options.Columns)*cellWidth
		y := options.Margin + float64(index/options.Columns)*cellHeight
		doc.Words = append(doc.Words, Word{
			Word: layout.Word{
				Text: word, Metrics: metrics,
				XMM:        x + (cellWidth-metrics.LeftMM-metrics.RightMM)/2,
				BaselineMM: y + (cellHeight+metrics.AscentMM-metrics.DescentMM)/2,
			},
			FontSize: size,
		})
	}
	return doc, nil
}
