package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsAndValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"application":{"name":"Test"},"vocabulary":{"file":"words.csv"}}`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Application.Name != "Test" || cfg.Application.Port != "8080" {
		t.Fatalf("unexpected application config: %+v", cfg.Application)
	}
	if cfg.Vocabulary.File != "words.csv" {
		t.Fatalf("unexpected vocabulary file: %q", cfg.Vocabulary.File)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("expected an error for a missing config")
	}
}

func TestLoadYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "application:\n  name: WortWiese-Test\n  port: \"18080\"\nvocabulary:\n  file: words.csv\n  metadata_file: meta.json\npage:\n  margin_mm: 15\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Application.Name != "WortWiese-Test" || cfg.Application.Port != "18080" {
		t.Fatalf("unexpected YAML application config: %+v", cfg.Application)
	}
	if cfg.Vocabulary.File != "words.csv" || cfg.Page.MarginMM != 15 {
		t.Fatalf("unexpected YAML config: %+v", cfg)
	}
}
