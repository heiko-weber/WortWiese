package rendering

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/cards"
	"github.com/heiko-weber/WortWiese/internal/layout"
	"golang.org/x/image/font/gofont/goregular"
)

func TestCardPDFUsesConfiguredFontAndPreservesWords(t *testing.T) {
	font, err := layout.ParseFont(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := cards.Prepare([]string{"Äpfel", "Fußball", "Äpfel"}, cards.DefaultOptions(), font)
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := CardPDF(doc, goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || !bytes.Contains(pdf, []byte("/FontFile2")) || !bytes.Contains(pdf, []byte("GoRegular")) {
		t.Fatal("configured font or valid PDF missing")
	}
	for _, command := range []string{"pdfinfo", "pdftotext"} {
		if _, err := exec.LookPath(command); err != nil {
			t.Skipf("%s not installed", command)
		}
	}
	path := filepath.Join(t.TempDir(), "cards.pdf")
	if err := os.WriteFile(path, pdf, 0600); err != nil {
		t.Fatal(err)
	}
	info, err := exec.Command("pdfinfo", path).CombinedOutput()
	if err != nil || !strings.Contains(string(info), "Pages:           1") || !strings.Contains(string(info), "A4") {
		t.Fatalf("unexpected PDF information: %s (%v)", info, err)
	}
	text, err := exec.Command("pdftotext", "-layout", path, "-").CombinedOutput()
	if err != nil || strings.Count(string(text), "Äpfel") != 2 || !strings.Contains(string(text), "Fußball") {
		t.Fatalf("unexpected PDF text: %q (%v)", text, err)
	}
}
