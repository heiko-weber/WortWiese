package assets_test

import (
	"bytes"
	"testing"

	"github.com/heiko-weber/WortWiese/assets"
	"github.com/heiko-weber/WortWiese/configs"
	"github.com/heiko-weber/WortWiese/internal/config"
	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func TestEmbeddedDefaults(t *testing.T) {
	cfg, err := config.Parse("default.yaml", configs.Default)
	if err != nil || cfg.Application.Port != "8181" {
		t.Fatalf("embedded config: %+v, %v", cfg.Application, err)
	}
	font, err := assets.Font()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := layout.ParseFont(font); err != nil {
		t.Fatal(err)
	}
	data, err := assets.Vocabulary()
	if err != nil {
		t.Fatal(err)
	}
	library, err := vocabulary.NewLibraryFromData(t.TempDir(), "wortliste.csv", data)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := library.Snapshot()
	if err != nil || len(snapshot.Entries) != 100 {
		t.Fatalf("embedded vocabulary: %d entries, %v", len(snapshot.Entries), err)
	}
	var notices bytes.Buffer
	if err := assets.WriteLicenses(&notices); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(notices.Bytes(), []byte("SIL OPEN FONT LICENSE")) ||
		!bytes.Contains(notices.Bytes(), []byte("licenses/gopdf-LICENSE")) {
		t.Fatal("embedded license notices are incomplete")
	}
}
