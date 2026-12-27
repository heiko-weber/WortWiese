package cards

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/assets"
	"github.com/heiko-weber/WortWiese/internal/layout"
)

func testFont(t *testing.T) *layout.FontMetrics {
	t.Helper()
	data, err := assets.Font()
	if err != nil {
		t.Fatal(err)
	}
	font, err := layout.ParseFont(data)
	if err != nil {
		t.Fatal(err)
	}
	return font
}

func TestReadCSV(t *testing.T) {
	got, err := ReadCSV(strings.NewReader("\ufeff\"Hund, Katze\",info\n\n Fußball \nFußball\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Hund, Katze", "Fußball", "Fußball"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for _, invalid := range []string{"\n", "\"unterminiert", "\xff"} {
		if _, err := ReadCSV(strings.NewReader(invalid)); err == nil {
			t.Errorf("expected error for %q", invalid)
		}
	}
}

func TestPrepareCentersWordsAndShrinks(t *testing.T) {
	font := testFont(t)
	opts := DefaultOptions()
	words := []string{"Äpfel", "Schokoladenkuchen"}
	doc, err := Prepare(words, opts, font)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Words) != len(words) {
		t.Fatalf("got %d words", len(doc.Words))
	}
	width := (PageWidth - 2*opts.Margin) / float64(opts.Columns)
	height := (PageHeight - 2*opts.Margin) / float64(opts.Rows)
	for i, word := range doc.Words {
		centerX := word.XMM + (word.Metrics.LeftMM+word.Metrics.RightMM)/2
		centerY := word.BaselineMM + (word.Metrics.DescentMM-word.Metrics.AscentMM)/2
		if math.Abs(centerX-(opts.Margin+(float64(i)+0.5)*width)) > 1e-8 ||
			math.Abs(centerY-(opts.Margin+height/2)) > 1e-8 {
			t.Errorf("word %q is not centered: %+v", word.Text, word)
		}
	}
	if doc.Words[1].FontSize >= opts.FontSize || doc.Words[1].FontSize < opts.MinFontSize {
		t.Fatalf("long word was not shrunk within bounds: %v", doc.Words[1].FontSize)
	}
}

func TestPrepareRejectsInvalidInput(t *testing.T) {
	font := testFont(t)
	opts := DefaultOptions()
	for _, test := range []struct {
		name  string
		words []string
		opts  Options
	}{
		{"empty", nil, opts},
		{"too many", make([]string, opts.Columns*opts.Rows+1), opts},
		{"control", []string{"Hund\nKatze"}, opts},
		{"invalid utf8", []string{"Hund\xff"}, opts},
		{"unsupported glyph", []string{"🐈"}, opts},
		{"too long", []string{strings.Repeat("Wort", 100)}, opts},
		{"invalid dimensions", []string{"Hund"}, Options{Columns: 1 << 20, Rows: 2, FontSize: 14, MinFontSize: 8, Margin: 5, LineWidth: .4}},
		{"nonfinite", []string{"Hund"}, Options{Columns: 4, Rows: 7, FontSize: 14, MinFontSize: 8, Margin: math.NaN(), LineWidth: .4}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Prepare(test.words, test.opts, font); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
