package layout

import (
	"math"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

func TestFontMetricsFromTrueType(t *testing.T) {
	metrics, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	narrow, err := metrics.Measure("iii", 16)
	if err != nil {
		t.Fatal(err)
	}
	wide, err := metrics.Measure("WWW", 16)
	if err != nil {
		t.Fatal(err)
	}
	if wide.AdvanceMM <= narrow.AdvanceMM {
		t.Fatalf("font widths not reflected: iii=%v WWW=%v", narrow.AdvanceMM, wide.AdvanceMM)
	}
	if _, err := metrics.Measure("ä ö ü Ä Ö Ü ß", 16); err != nil {
		t.Fatal(err)
	}
	double, err := metrics.Measure("WWW", 32)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(double.AdvanceMM-2*wide.AdvanceMM) > 0.000001 {
		t.Fatalf("unexpected font scaling: %v versus %v", double.AdvanceMM, wide.AdvanceMM)
	}
}

func TestFontMetricsLetterSpacing(t *testing.T) {
	metrics, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	normal, err := metrics.Measure("Äpfel", 16)
	if err != nil {
		t.Fatal(err)
	}
	for _, spacing := range []float64{-0.5 * 25.4 / 72, 0, 25.4 / 72, 2 * 25.4 / 72} {
		spaced, err := metrics.MeasureSpaced("Äpfel", 16, spacing)
		if err != nil {
			t.Fatal(err)
		}
		if diff := spaced.AdvanceMM - normal.AdvanceMM; math.Abs(diff-4*spacing) > 1e-9 {
			t.Fatalf("spacing %v: advance difference %v, want %v", spacing, diff, 4*spacing)
		}
		if spacing == 0 && spaced != normal {
			t.Fatal("zero spacing must preserve the original metrics")
		}
		single, err := metrics.MeasureSpaced("Ä", 16, spacing)
		if err != nil {
			t.Fatal(err)
		}
		original, err := metrics.Measure("Ä", 16)
		if err != nil || single != original {
			t.Fatalf("spacing changed a single glyph: %v", err)
		}
	}
	if _, err := metrics.MeasureSpaced("Haus", 16, math.NaN()); err == nil {
		t.Fatal("expected invalid spacing error")
	}
}

func TestFontMetricsRejectInvalidInput(t *testing.T) {
	if _, err := ParseFont([]byte("not a font")); err == nil {
		t.Fatal("expected invalid font error")
	}
	metrics, err := ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"", " ", "\xff", "\U0010ffff"} {
		if _, err := metrics.Measure(text, 16); err == nil {
			t.Fatalf("expected error for %q", text)
		}
	}
	if _, err := metrics.Measure("Wort", math.Inf(1)); err == nil {
		t.Fatal("expected invalid font size error")
	}
}
