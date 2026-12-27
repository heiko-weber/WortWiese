package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"github.com/heiko-weber/WortWiese/assets"
	"github.com/heiko-weber/WortWiese/configs"
	"github.com/heiko-weber/WortWiese/internal/config"
	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
	"github.com/heiko-weber/WortWiese/internal/web"
)

const defaultConfig = "configs/default.yaml"

func main() {
	configFile := flag.String("config", defaultConfig, "path to the configuration file")
	dataDir := flag.String("data-dir", "", "Wortlisten-Ordner (Standard: lokaler Benutzerdatenordner)")
	listenHost := flag.String("listen-host", "127.0.0.1", "HTTP-Bind-Adresse (Standard: 127.0.0.1)")
	licenses := flag.Bool("licenses", false, "Lizenzhinweise anzeigen")
	flag.Parse()

	if *licenses {
		if err := assets.WriteLicenses(os.Stdout); err != nil {
			log.Fatalf("Lizenzhinweise ausgeben: %v", err)
		}
		return
	}
	explicitConfig := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "config" {
			explicitConfig = true
		}
	})
	configPath, assetDir := *configFile, ""
	if !explicitConfig {
		executable, err := os.Executable()
		if err != nil {
			log.Fatalf("Programmverzeichnis ermitteln: %v", err)
		}
		configPath, assetDir, err = defaultConfigLocation(executable)
		if err != nil {
			log.Fatal(err)
		}
	}
	embedded := false
	if !explicitConfig {
		if _, err := os.Stat(configPath); errors.Is(err, os.ErrNotExist) {
			embedded = true
		} else if err != nil {
			log.Fatalf("Standardkonfiguration prüfen: %v", err)
		}
	}
	var cfg config.Config
	var err error
	if embedded {
		cfg, err = config.Parse(defaultConfig, configs.Default)
	} else {
		cfg, err = config.Load(configPath)
	}
	if err != nil {
		log.Fatal(err)
	}

	dir := *dataDir
	if dir == "" {
		dir, err = vocabulary.UserLibraryDir()
		if err != nil {
			log.Fatal(err)
		}
	}
	var editor *vocabulary.Library
	var fontData []byte
	if embedded {
		data, err := assets.Vocabulary()
		if err != nil {
			log.Fatalf("Standardwortliste lesen: %v", err)
		}
		editor, err = vocabulary.NewLibraryFromData(dir, "wortliste.csv", data)
		if err != nil {
			log.Fatal(err)
		}
		fontData, err = assets.Font()
		if err != nil {
			log.Fatalf("Standardschrift lesen: %v", err)
		}
	} else {
		edited := ""
		if filepath.Clean(cfg.Vocabulary.File) == filepath.Clean("assets/vocabulary/wortliste.csv") {
			candidate := filepath.Join(assetDir, "assets", "vocabulary", "wortliste_bearbeitet.csv")
			if _, err := os.Stat(candidate); err == nil {
				edited = candidate
			} else if !os.IsNotExist(err) {
				log.Fatal(err)
			}
		}
		cfg.Vocabulary.File = assetPath(assetDir, cfg.Vocabulary.File)
		cfg.Vocabulary.MetadataFile = assetPath(assetDir, cfg.Vocabulary.MetadataFile)
		cfg.Font.File = assetPath(assetDir, cfg.Font.File)
		editor, err = vocabulary.NewLibrary(dir, cfg.Vocabulary.File, cfg.Vocabulary.MetadataFile, edited)
		if err != nil {
			log.Fatal(err)
		}
		fontData, err = os.ReadFile(cfg.Font.File)
		if err != nil {
			log.Fatalf("Schriftdatei %q: %v", cfg.Font.File, err)
		}
	}
	snapshot, err := editor.Snapshot()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Wortliste geladen: %d Einträge", len(snapshot.Entries))

	settings, err := searchSettings(cfg)
	if err != nil {
		log.Fatal(err)
	}
	handler, err := web.New(snapshot.Entries, fontData, settings, editor)
	if err != nil {
		log.Fatal(err)
	}

	addr := net.JoinHostPort(*listenHost, cfg.Application.Port)
	log.Printf("WortWiese listening at http://%s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil && err != os.ErrClosed {
		log.Fatal(err)
	}
}

func defaultConfigLocation(executable string) (string, string, error) {
	dir := filepath.Dir(executable)
	path := filepath.Join(dir, defaultConfig)
	if _, err := os.Stat(path); err == nil {
		return path, dir, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", "", fmt.Errorf("Standardkonfiguration prüfen: %w", err)
	}
	return defaultConfig, "", nil
}

func assetPath(dir, path string) string {
	if dir == "" || path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}

func searchSettings(cfg config.Config) (layout.Settings, error) {
	if cfg.Page.Format != "" && cfg.Page.Format != "A4" {
		return layout.Settings{}, fmt.Errorf("nur das Seitenformat A4 wird unterstützt")
	}
	if cfg.Page.Orientation != "" && cfg.Page.Orientation != "portrait" && cfg.Page.Orientation != "landscape" {
		return layout.Settings{}, fmt.Errorf("ungültige Seitenausrichtung %q", cfg.Page.Orientation)
	}
	if cfg.Exercise.ShowGuidelines {
		return layout.Settings{}, fmt.Errorf("Schreiblinien werden für die Wortsuchübung noch nicht unterstützt")
	}
	settings := layout.DefaultSettings()
	settings.Landscape = cfg.Page.Orientation == "landscape"
	settings.MarginMM = cfg.Page.MarginMM
	settings.FontSizePt = cfg.Font.SizePt
	if cfg.Layout.LineSpacingMM != 0 {
		settings.LineSpacingMM = cfg.Layout.LineSpacingMM
	}
	settings.HeaderText = "Name: __________________   Datum: __________"
	settings.HeaderHeightMM = 12 + settings.LineSpacingMM
	return settings, nil
}

func loadVocabulary(cfg config.Vocabulary) (vocabulary.Vocabulary, error) {
	if cfg.File == "" {
		return vocabulary.Vocabulary{}, fmt.Errorf("vocabulary.file ist nicht konfiguriert")
	}
	return vocabulary.Load(cfg.File, cfg.MetadataFile)
}
