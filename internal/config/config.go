package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Application Application `json:"application" yaml:"application"`
	Vocabulary  Vocabulary  `json:"vocabulary" yaml:"vocabulary"`
	Page        Page        `json:"page" yaml:"page"`
	Font        Font        `json:"font" yaml:"font"`
	Layout      Layout      `json:"layout" yaml:"layout"`
	Exercise    Exercise    `json:"exercise" yaml:"exercise"`
}

type Application struct {
	Name string `json:"name" yaml:"name"`
	Port string `json:"port" yaml:"port"`
}

type Vocabulary struct {
	File         string `json:"file" yaml:"file"`
	MetadataFile string `json:"metadata_file" yaml:"metadata_file"`
}

type Page struct {
	Format      string  `json:"format" yaml:"format"`
	Orientation string  `json:"orientation" yaml:"orientation"`
	MarginMM    float64 `json:"margin_mm" yaml:"margin_mm"`
}

type Font struct {
	File   string  `json:"file" yaml:"file"`
	SizePt float64 `json:"size_pt" yaml:"size_pt"`
	Embed  bool    `json:"embed" yaml:"embed"`
}

type Layout struct {
	Mode               string  `json:"mode" yaml:"mode"`
	WordDirection      string  `json:"word_direction" yaml:"word_direction"`
	PlacementDirection string  `json:"placement_direction" yaml:"placement_direction"`
	RowDirection       string  `json:"row_direction" yaml:"row_direction"`
	WordSpacingMM      float64 `json:"word_spacing_mm" yaml:"word_spacing_mm"`
	LineSpacingMM      float64 `json:"line_spacing_mm" yaml:"line_spacing_mm"`
}

type Exercise struct {
	Order          string `json:"order" yaml:"order"`
	Seed           string `json:"seed" yaml:"seed"`
	Repeat         int    `json:"repeat" yaml:"repeat"`
	ShowGuidelines bool   `json:"show_guidelines" yaml:"show_guidelines"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("configuration file %q: %w", path, err)
	}
	return Parse(path, data)
}

func Parse(path string, data []byte) (Config, error) {
	var cfg Config
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("configuration file %q: invalid YAML: %w", path, err)
		}
	case ".json":
		if err := json.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("configuration file %q: invalid JSON: %w", path, err)
		}
	default:
		return Config{}, fmt.Errorf("configuration file %q: unsupported format %q (use .yaml, .yml or .json)", path, filepath.Ext(path))
	}
	if cfg.Application.Name == "" {
		cfg.Application.Name = "WortWiese"
	}
	if cfg.Application.Port == "" {
		cfg.Application.Port = "8080"
	}
	if cfg.Font.SizePt == 0 {
		cfg.Font.SizePt = 16
	}
	if cfg.Page.MarginMM == 0 {
		cfg.Page.MarginMM = 15
	}
	return cfg, nil
}
