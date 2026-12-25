package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/config"
	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func TestDefaultConfigLocation(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "wortwiese")
	path, assets, err := defaultConfigLocation(executable)
	if err != nil || path != defaultConfig || assets != "" {
		t.Fatalf("missing packaged config: %q %q %v", path, assets, err)
	}
	if err := os.Mkdir(filepath.Join(dir, "configs"), 0755); err != nil {
		t.Fatal(err)
	}
	packaged := filepath.Join(dir, defaultConfig)
	if err := os.WriteFile(packaged, []byte("application: {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	path, assets, err = defaultConfigLocation(executable)
	if err != nil || path != packaged || assets != dir {
		t.Fatalf("packaged config: %q %q %v", path, assets, err)
	}
	if got := assetPath(assets, "assets/fonts/font.ttf"); got != filepath.Join(dir, "assets", "fonts", "font.ttf") {
		t.Fatalf("relative asset path: %q", got)
	}
	if got := assetPath(assets, ""); got != "" {
		t.Fatalf("empty path changed: %q", got)
	}
	absolute := filepath.Join(t.TempDir(), "font.ttf")
	if got := assetPath(assets, absolute); got != absolute {
		t.Fatalf("absolute path changed: %q", got)
	}
}

func TestLoadConfiguredVocabulary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "words.csv")
	if err := os.WriteFile(path, []byte("id,word,kind\n1,Äpfel,word\n2,die Zeit,phrase\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := loadVocabulary(config.Vocabulary{File: path})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 2 || got.Entries[0].Word != "Äpfel" || got.Entries[1].Word != "die Zeit" {
		t.Fatalf("unexpected entries: %+v", got.Entries)
	}
}

func TestLoadConfiguredVocabularyErrors(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.Vocabulary
		want string
	}{
		{"missing configuration", config.Vocabulary{}, "vocabulary.file"},
		{"missing file", config.Vocabulary{File: filepath.Join(t.TempDir(), "missing.csv")}, "missing.csv"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadVocabulary(tt.cfg)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestDefaultVocabulary(t *testing.T) {
	cfg, err := config.Load(filepath.Join("..", "..", "configs", "default.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	cfg.Vocabulary.File = filepath.Join("..", "..", cfg.Vocabulary.File)
	words, err := loadVocabulary(cfg.Vocabulary)
	if err != nil {
		t.Fatal(err)
	}
	if len(words.Entries) != 100 {
		t.Fatalf("expected 100 entries, got %d", len(words.Entries))
	}
}

func TestSearchLeavesEmptyLineAfterHeader(t *testing.T) {
	cfg, err := config.Load(filepath.Join("..", "..", "configs", "default.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	font, err := layout.LoadFont(filepath.Join("..", "..", cfg.Font.File))
	if err != nil {
		t.Fatal(err)
	}
	for _, spacing := range []float64{14, 18, 22} {
		cfg.Layout.LineSpacingMM = spacing
		settings, err := searchSettings(cfg)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := layout.ArrangeSearch([]vocabulary.Entry{{ID: "a", Word: "Haus"}}, nil, settings, font)
		if err != nil {
			t.Fatal(err)
		}
		first := doc.Pages[0].Lines[0].Words[0]
		headerBottom := doc.Header.BaselineMM + doc.Header.Metrics.DescentMM
		firstTop := first.BaselineMM - first.Metrics.AscentMM
		if gap := firstTop - headerBottom; gap < spacing {
			t.Fatalf("header gap = %v mm, want at least one line (%v mm)", gap, spacing)
		}
	}
}
