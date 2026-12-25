package vocabulary

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

var (
	ErrEditConflict = errors.New("Wortliste wurde zwischenzeitlich geändert")
	ErrEditInvalid  = errors.New("ungültige Wortliste")
)

const copyMarker = "WortWiese bearbeitete Wortliste\n"

type Snapshot struct {
	Entries    []Entry `json:"entries"`
	Revision   string  `json:"revision"`
	HasCopy    bool    `json:"has_copy"`
	CopyName   string  `json:"copy_name"`
	SourcePath string  `json:"source_path"`
	ActivePath string  `json:"active_path"`
	data       []byte
	path       string
}

type Editor struct {
	sourcePath string
	copyPath   string
	mu         sync.Mutex
}

func NewEditor(sourcePath, metadataPath string) (*Editor, error) {
	if _, err := Load(sourcePath, metadataPath); err != nil {
		return nil, err
	}
	copyPath := sourcePath + "_bearbeitet.csv"
	if strings.EqualFold(filepath.Ext(sourcePath), ".csv") {
		copyPath = strings.TrimSuffix(sourcePath, filepath.Ext(sourcePath)) + "_bearbeitet.csv"
	}
	editor := &Editor{
		sourcePath: sourcePath,
		copyPath:   copyPath,
	}
	snapshot, err := editor.Snapshot()
	if err != nil {
		return nil, err
	}
	if !snapshot.HasCopy {
		if err := editor.migrateLegacyCopy(); err != nil {
			return nil, err
		}
	}
	if _, err := editor.Snapshot(); err != nil {
		return nil, err
	}
	return editor, nil
}

func (e *Editor) markerContent() string {
	return copyMarker + filepath.Base(e.sourcePath) + "\n"
}

func (e *Editor) migrateLegacyCopy() error {
	legacyPath := e.sourcePath + ".bearbeitet.csv"
	data, err := os.ReadFile(legacyPath)
	if errors.Is(err, os.ErrNotExist) {
		if _, markerErr := os.Lstat(legacyPath + ".wortwiese"); markerErr == nil {
			return fmt.Errorf("Markierung der bisherigen Kopie vorhanden, aber %q fehlt", legacyPath)
		} else if !errors.Is(markerErr, os.ErrNotExist) {
			return fmt.Errorf("Markierung der bisherigen Kopie prüfen: %w", markerErr)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("Bisherige Kopie lesen: %w", err)
	}
	marker, err := os.ReadFile(legacyPath + ".wortwiese")
	if err != nil {
		return fmt.Errorf("Bisherige Kopie %q kann nicht übernommen werden: Markierung lesen: %w", legacyPath, err)
	}
	if string(marker) != copyMarker {
		return fmt.Errorf("Bisherige Kopie %q hat eine ungültige Markierung", legacyPath)
	}
	if _, err := loadEntriesData(legacyPath, data); err != nil {
		return fmt.Errorf("Bisherige Kopie prüfen: %w", err)
	}
	file, err := os.OpenFile(e.copyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("Bisherige Kopie übernehmen: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("Neue Kopie schreiben; bisherige Kopie bleibt erhalten: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("Neue Kopie synchronisieren; bisherige Kopie bleibt erhalten: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("Neue Kopie schließen; bisherige Kopie bleibt erhalten: %w", err)
	}
	if err := e.writeMarker(); err != nil {
		return fmt.Errorf("Neue Kopie markieren; bisherige Kopie bleibt erhalten: %w", err)
	}
	return nil
}

func (e *Editor) writeMarker() error {
	marker, err := os.OpenFile(e.copyPath+".wortwiese", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err := marker.WriteString(e.markerContent()); err != nil {
		marker.Close()
		return err
	}
	return marker.Close()
}

func (e *Editor) Snapshot() (Snapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.snapshot()
}

func (e *Editor) snapshot() (Snapshot, error) {
	data, err := os.ReadFile(e.copyPath)
	hasCopy := err == nil
	path := e.copyPath
	if errors.Is(err, os.ErrNotExist) {
		if _, markerErr := os.Lstat(e.copyPath + ".wortwiese"); markerErr == nil {
			return Snapshot{}, fmt.Errorf("Markierung der bearbeiteten Wortliste vorhanden, aber Kopie %q fehlt", e.copyPath)
		} else if !errors.Is(markerErr, os.ErrNotExist) {
			return Snapshot{}, fmt.Errorf("Markierung der Wortliste prüfen: %w", markerErr)
		}
		path = e.sourcePath
		data, err = os.ReadFile(path)
	} else if err == nil {
		marker, markerErr := os.ReadFile(e.copyPath + ".wortwiese")
		if errors.Is(markerErr, os.ErrNotExist) {
			return Snapshot{}, fmt.Errorf("Datei %q ist nicht als WortWiese-Kopie gekennzeichnet und wird nicht überschrieben", e.copyPath)
		}
		if markerErr != nil {
			return Snapshot{}, fmt.Errorf("Markierung der Wortliste lesen: %w", markerErr)
		}
		if string(marker) != e.markerContent() {
			return Snapshot{}, fmt.Errorf("ungültige Markierung der Wortliste %q", e.copyPath)
		}
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("Wortliste lesen: %w", err)
	}
	entries, err := loadEntriesData(path, data)
	if err != nil {
		return Snapshot{}, err
	}
	hash := sha256.New()
	hash.Write([]byte(e.sourcePath))
	hash.Write([]byte{0})
	if hasCopy {
		hash.Write([]byte("copy:"))
	} else {
		hash.Write([]byte("source:"))
	}
	hash.Write(data)
	return Snapshot{
		Entries: entries, Revision: hex.EncodeToString(hash.Sum(nil)), HasCopy: hasCopy,
		CopyName: filepath.Base(e.copyPath), SourcePath: e.sourcePath, ActivePath: path,
		data: data, path: path,
	}, nil
}

func (e *Editor) Save(revision string, entries []Entry) (Snapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	current, err := e.snapshot()
	if err != nil {
		return Snapshot{}, err
	}
	if revision == "" || revision != current.Revision {
		return Snapshot{}, ErrEditConflict
	}
	data, err := prepareChanges(current, entries)
	if err != nil {
		return Snapshot{}, err
	}

	file, err := os.CreateTemp(filepath.Dir(e.copyPath), ".wortwiese-*.tmp")
	if err != nil {
		return Snapshot{}, fmt.Errorf("Kopie vorbereiten: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if _, err := file.Write(data); err != nil {
		file.Close()
		return Snapshot{}, fmt.Errorf("Kopie schreiben: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return Snapshot{}, fmt.Errorf("Kopie synchronisieren: %w", err)
	}
	if err := file.Close(); err != nil {
		return Snapshot{}, fmt.Errorf("Kopie schließen: %w", err)
	}
	latest, err := e.snapshot()
	if err != nil {
		return Snapshot{}, err
	}
	if latest.Revision != current.Revision {
		return Snapshot{}, ErrEditConflict
	}
	if !current.HasCopy {
		if err := os.Link(tempPath, e.copyPath); err != nil {
			if errors.Is(err, os.ErrExist) {
				return Snapshot{}, ErrEditConflict
			}
			return Snapshot{}, fmt.Errorf("Kopie speichern: %w", err)
		}
		if err := e.writeMarker(); err != nil {
			return Snapshot{}, fmt.Errorf("Kopie wurde erstellt, aber ihre Markierung konnte nicht angelegt werden: %w", err)
		}
	} else if err := os.Rename(tempPath, e.copyPath); err != nil {
		return Snapshot{}, fmt.Errorf("Kopie speichern: %w", err)
	}
	return e.snapshot()
}

func prepareChanges(current Snapshot, entries []Entry) ([]byte, error) {
	if strings.EqualFold(filepath.Ext(current.path), ".csv") {
		reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(current.data, []byte{0xef, 0xbb, 0xbf})))
		header, err := reader.Read()
		if err != nil {
			return nil, fmt.Errorf("CSV-Kopf lesen: %w", err)
		}
		if len(header) != 3 {
			return nil, fmt.Errorf("%w: Listen mit zusätzlichen CSV-Spalten können nicht bearbeitet werden", ErrEditInvalid)
		}
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("%w: Bitte mindestens einen Eintrag behalten", ErrEditInvalid)
	}
	known := make(map[string]bool, len(current.Entries))
	for _, entry := range current.Entries {
		known[entry.ID] = true
	}
	entries = append([]Entry(nil), entries...)
	seenIDs := make(map[string]bool, len(entries))
	seenWords := make(map[string]bool, len(entries))
	for i := range entries {
		if strings.TrimSpace(entries[i].Word) == "" {
			return nil, fmt.Errorf("%w: Wörter dürfen nicht leer sein", ErrEditInvalid)
		}
		if entries[i].Kind != "word" && entries[i].Kind != "phrase" {
			return nil, fmt.Errorf("%w: Ungültige Eintragsart", ErrEditInvalid)
		}
		if seenWords[entries[i].Word] {
			return nil, fmt.Errorf("%w: Das Wort %q kommt mehrfach vor", ErrEditInvalid, entries[i].Word)
		}
		seenWords[entries[i].Word] = true
		if entries[i].ID == "" {
			var id [16]byte
			if _, err := rand.Read(id[:]); err != nil {
				return nil, fmt.Errorf("Eintrags-ID erzeugen: %w", err)
			}
			entries[i].ID = "ww-" + hex.EncodeToString(id[:])
			if known[entries[i].ID] {
				return nil, fmt.Errorf("neue Eintrags-ID ist bereits vorhanden")
			}
			known[entries[i].ID] = true
		} else if !known[entries[i].ID] {
			return nil, fmt.Errorf("%w: unbekannte Eintrags-ID %q", ErrEditInvalid, entries[i].ID)
		}
		if seenIDs[entries[i].ID] {
			return nil, fmt.Errorf("%w: Eintrag %q kommt mehrfach vor", ErrEditInvalid, entries[i].ID)
		}
		seenIDs[entries[i].ID] = true
	}
	collator := collate.New(language.German)
	sort.SliceStable(entries, func(i, j int) bool {
		return collator.CompareString(entries[i].Word, entries[j].Word) < 0
	})
	var data bytes.Buffer
	writer := csv.NewWriter(&data)
	if err := writer.Write([]string{"id", "word", "kind"}); err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if err := writer.Write([]string{entry.ID, entry.Word, entry.Kind}); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	if _, err := loadEntriesData("wortliste.csv", data.Bytes()); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEditInvalid, err)
	}
	return data.Bytes(), nil
}
