package rendering

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/exercises"
	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/selection"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
	"golang.org/x/image/font/gofont/goregular"
)

func testFont(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func makeDocument(t *testing.T, data []byte, landscape bool) layout.Document {
	t.Helper()
	font, err := layout.ParseFont(data)
	if err != nil {
		t.Fatal(err)
	}
	settings := layout.DefaultSettings()
	settings.Landscape = landscape
	settings.HeaderText = "Name"
	settings.HeaderHeightMM = 12
	settings.GuidelineOffsetsMM = []float64{-3, 0, 3}
	entries := []vocabulary.Entry{
		{ID: "1", Word: "Äpfel"},
		{ID: "2", Word: "über"},
		{ID: "3", Word: "Straße"},
		{ID: "4", Word: "Öl"},
		{ID: "5", Word: "Übung"},
		{ID: "6", Word: "die Größe"},
		{ID: "7", Word: "ä ö ü Ä Ö Ü ß"},
	}
	doc, err := layout.Arrange(entries, settings, font)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestPDFEmbeddedFontAndUnicode(t *testing.T) {
	data := testFont(t)
	doc := makeDocument(t, data, false)
	result, err := PDF(doc, data)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF-")) || !bytes.Contains(result, []byte("/FontFile2")) || !bytes.Contains(result, []byte("/ToUnicode")) {
		t.Fatal("PDF or embedded Unicode font missing")
	}
	repeated, err := PDF(doc, data)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(result, repeated) {
		t.Fatal("identical inputs produced different PDFs")
	}

	t.Run("external PDF inspection", func(t *testing.T) {
		for _, command := range []string{"pdfinfo", "pdffonts", "pdftotext"} {
			if _, err := exec.LookPath(command); err != nil {
				t.Skipf("%s not installed", command)
			}
		}
		path := filepath.Join(t.TempDir(), "test.pdf")
		if err := os.WriteFile(path, result, 0600); err != nil {
			t.Fatal(err)
		}
		run := func(name string, args ...string) string {
			t.Helper()
			output, err := exec.Command(name, args...).CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v: %s", name, err, output)
			}
			return string(output)
		}
		if info := run("pdfinfo", path); !strings.Contains(info, "A4") {
			t.Fatalf("unexpected page format: %s", info)
		}
		fonts := run("pdffonts", path)
		foundFont := false
		for _, line := range strings.Split(fonts, "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 9 && strings.HasPrefix(fields[0], "Playwrite") && fields[4] == "yes" && fields[6] == "yes" {
				foundFont = true
			}
		}
		if !foundFont {
			t.Fatalf("expected embedded Playwrite font: %s", fonts)
		}
		text := run("pdftotext", "-enc", "UTF-8", "-raw", path, "-")
		last := -1
		for _, word := range []string{"Name", "Äpfel", "über", "Straße", "Öl", "Übung", "die Größe", "ä ö ü Ä Ö Ü ß"} {
			index := strings.Index(text, word)
			if index < 0 || index <= last {
				t.Fatalf("missing or reordered %q in extracted text %q", word, text)
			}
			last = index
		}
	})
}

func TestPDFLetterSpacing(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	help, helpErr := exec.Command("pdftotext", "-h").CombinedOutput()
	if helpErr != nil && len(help) == 0 {
		t.Fatalf("pdftotext help: %v", helpErr)
	}
	if !strings.Contains(string(help), "-bbox") {
		t.Skip("pdftotext does not support -bbox")
	}
	data := testFont(t)
	font, err := layout.ParseFont(data)
	if err != nil {
		t.Fatal(err)
	}
	boxes := make(map[float64]map[string]float64)
	for _, spacingPt := range []float64{-0.5, 0, 1, 2} {
		settings := layout.DefaultSettings()
		settings.HeaderText = "Name"
		settings.HeaderHeightMM = 12
		settings.LetterSpacingMM = spacingPt * 25.4 / 72
		doc, err := layout.Arrange([]vocabulary.Entry{{ID: "a", Word: "Haus"}}, settings, font)
		if err != nil {
			t.Fatal(err)
		}
		pdf, err := PDF(doc, data)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "spacing.pdf")
		if err := os.WriteFile(path, pdf, 0600); err != nil {
			t.Fatal(err)
		}
		output, err := exec.Command("pdftotext", "-bbox", path, "-").CombinedOutput()
		if err != nil {
			t.Fatalf("pdftotext: %v: %s", err, output)
		}
		boxes[spacingPt] = make(map[string]float64)
		for _, word := range []string{"Name", "Haus"} {
			pattern := regexp.MustCompile(`<word xMin="([^"]+)" yMin="[^"]+" xMax="([^"]+)" yMax="[^"]+">` + word + `</word>`)
			match := pattern.FindSubmatch(output)
			if match == nil {
				t.Fatalf("missing %s in %s", word, output)
			}
			left, err := strconv.ParseFloat(string(match[1]), 64)
			if err != nil {
				t.Fatal(err)
			}
			right, err := strconv.ParseFloat(string(match[2]), 64)
			if err != nil {
				t.Fatal(err)
			}
			boxes[spacingPt][word] = right - left
		}
	}
	for _, spacingPt := range []float64{-0.5, 1, 2} {
		if math.Abs(boxes[spacingPt]["Name"]-boxes[0]["Name"]) > 0.01 {
			t.Fatalf("header width changed: %v", boxes)
		}
		if diff := boxes[spacingPt]["Haus"] - boxes[0]["Haus"]; math.Abs(diff-3*spacingPt) > 0.05 {
			t.Fatalf("spacing %v pt changed PDF text width by %v pt", spacingPt, diff)
		}
	}
}

func TestPDFRejectsFontMismatch(t *testing.T) {
	doc := makeDocument(t, testFont(t), false)
	if _, err := PDF(doc, goregular.TTF); err == nil {
		t.Fatal("expected a font mismatch error")
	}
	if _, err := PDF(doc, []byte("not a font")); err == nil {
		t.Fatal("expected an invalid font error")
	}
	doc.LetterSpacingMM = 25.4 / 72
	if _, err := PDF(doc, testFont(t)); err == nil {
		t.Fatal("expected a letter spacing mismatch error")
	}
	doc.LetterSpacingMM = 0
	doc.FontSizePt = 16.0001
	if _, err := PDF(doc, testFont(t)); err == nil {
		t.Fatal("expected an error for unsupported font size precision")
	}
}

func TestPDFMultipleLandscapePages(t *testing.T) {
	data := testFont(t)
	font, err := layout.ParseFont(data)
	if err != nil {
		t.Fatal(err)
	}
	settings := layout.DefaultSettings()
	settings.Landscape = true
	settings.HeaderHeightMM = 130
	settings.HeaderText = "Name"
	entries := make([]vocabulary.Entry, 100)
	for i := range entries {
		entries[i] = vocabulary.Entry{ID: string(rune(i + 1)), Word: "Baum"}
	}
	doc, err := layout.Arrange(entries, settings, font)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Pages) < 2 {
		t.Fatal("expected multiple pages")
	}
	result, err := PDF(doc, data)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF-")) {
		t.Fatal("expected PDF output")
	}
	if _, err := exec.LookPath("pdfinfo"); err == nil {
		path := filepath.Join(t.TempDir(), "landscape.pdf")
		if err := os.WriteFile(path, result, 0600); err != nil {
			t.Fatal(err)
		}
		output, err := exec.Command("pdfinfo", path).CombinedOutput()
		if err != nil {
			t.Fatalf("unexpected landscape PDF: %v: %s", err, output)
		}
		var width, height float64
		for _, line := range strings.Split(string(output), "\n") {
			if strings.HasPrefix(line, "Page size:") {
				_, err = fmt.Sscanf(line, "Page size: %f x %f", &width, &height)
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := exec.LookPath("pdftotext"); err == nil {
				path := filepath.Join(t.TempDir(), "landscape.pdf")
				if err := os.WriteFile(path, result, 0600); err != nil {
					t.Fatal(err)
				}
				output, err := exec.Command("pdftotext", "-enc", "UTF-8", "-raw", path, "-").CombinedOutput()
				if err != nil {
					t.Fatalf("pdftotext: %v: %s", err, output)
				}
				if strings.Count(string(output), "Name") != len(doc.Pages) || strings.Count(string(output), "Baum") != len(entries) {
					t.Fatalf("unexpected page contents: %s", output)
				}
			}
		}
		if math.Abs(width-297*72/25.4) > 0.1 || math.Abs(height-210*72/25.4) > 0.1 {
			t.Fatalf("unexpected landscape dimensions: %v x %v", width, height)
		}
	}
}

func TestPDFContainsOnlySelectedWordsInGeneratedOrder(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}

	entries := []vocabulary.Entry{{ID: "a", Word: "Haus"}, {ID: "b", Word: "Baum"}, {ID: "c", Word: "Katze"}, {ID: "d", Word: "Öl"}}
	selected, err := selection.New(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := selected.Set([]string{"a", "c", "d"}, true); err != nil {
		t.Fatal(err)
	}
	exercise, err := exercises.Generate(selected, 42)
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]vocabulary.Entry, len(entries))
	for _, entry := range entries {
		byID[entry.ID] = entry
	}
	var ordered []vocabulary.Entry
	var expected []string
	for _, id := range exercise.Order() {
		ordered = append(ordered, byID[id])
		expected = append(expected, byID[id].Word)
	}
	data := testFont(t)
	font, err := layout.ParseFont(data)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := layout.Arrange(ordered, layout.DefaultSettings(), font)
	if err != nil {
		t.Fatal(err)
	}
	result, err := PDF(doc, data)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "selection.pdf")
	if err := os.WriteFile(path, result, 0600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command("pdftotext", "-enc", "UTF-8", "-raw", path, "-").CombinedOutput()
	if err != nil {
		t.Fatalf("pdftotext: %v: %s", err, output)
	}
	if got := strings.Fields(string(output)); strings.Join(got, "|") != strings.Join(expected, "|") {
		t.Fatalf("got %q, want %q", got, expected)
	}
}

func TestSearchPDFContainsGeneratedFillers(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	entries := []vocabulary.Entry{{ID: "a", Word: "Haus"}, {ID: "b", Word: "Baum"}, {ID: "c", Word: "Katze"}, {ID: "d", Word: "Öl"}}
	selected, err := selection.New(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := selected.Set([]string{"a", "c", "d"}, true); err != nil {
		t.Fatal(err)
	}
	exercise, err := exercises.Generate(selected, 42)
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]vocabulary.Entry, len(entries))
	for _, entry := range entries {
		byID[entry.ID] = entry
	}
	var ordered []vocabulary.Entry
	var expected strings.Builder
	for i, id := range exercise.Order() {
		if i > 0 {
			expected.WriteString(exercise.Fillers()[i-1])
		}
		ordered = append(ordered, byID[id])
		expected.WriteString(byID[id].Word)
	}
	data := testFont(t)
	font, err := layout.ParseFont(data)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := layout.ArrangeSearch(ordered, exercise.Fillers(), layout.DefaultSettings(), font)
	if err != nil {
		t.Fatal(err)
	}
	result, err := PDF(doc, data)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "search.pdf")
	if err := os.WriteFile(path, result, 0600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command("pdftotext", "-enc", "UTF-8", "-raw", path, "-").CombinedOutput()
	if err != nil {
		t.Fatalf("pdftotext: %v: %s", err, output)
	}
	if got := strings.Join(strings.Fields(string(output)), ""); got != expected.String() {
		t.Fatalf("got %q, want %q", got, expected.String())
	}
}
