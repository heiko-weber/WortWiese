package vocabulary

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type Library struct {
	mu       sync.Mutex
	dir      string
	active   string
	editor   *Editor
	external *Snapshot
}

type Sources struct {
	Directory    string   `json:"directory"`
	Names        []string `json:"names"`
	Active       string   `json:"active"`
	Revision     string   `json:"revision"`
	ExternalName string   `json:"external_name,omitempty"`
}

func UserLibraryDir() (string, error) {
	var base string
	if runtime.GOOS == "linux" {
		base = os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(base) {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".local", "share")
		}
	} else {
		var err error
		base, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}
	return filepath.Join(base, "WortWiese", "Wortlisten"), nil
}

func NewLibrary(dir, initial, metadata, edited string) (*Library, error) {
	return newLibrary(dir, initial, metadata, edited, nil, false)
}

func NewLibraryFromData(dir, name string, data []byte) (*Library, error) {
	if name == "" || filepath.Base(name) != name || strings.ContainsAny(name, `/\`) {
		return nil, fmt.Errorf("ungültiger Name für die Standardwortliste")
	}
	return newLibrary(dir, name, "", "", data, true)
}

func newLibrary(dir, initial, metadata, edited string, initialData []byte, embedded bool) (*Library, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("Wortlisten-Ordner erstellen: %w", err)
	}
	l := &Library{dir: dir}
	initializing := filepath.Join(dir, ".initialisierung")
	if _, err := os.Lstat(initializing); err == nil {
		return nil, fmt.Errorf("Unvollständige Einrichtung in %q; Dateien prüfen und Markierung %q entfernen", dir, initializing)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("Einrichtung prüfen: %w", err)
	}
	state, stateErr := os.ReadFile(filepath.Join(dir, ".aktive-wortliste"))
	if stateErr != nil && !errors.Is(stateErr, os.ErrNotExist) {
		return nil, fmt.Errorf("Aktive Wortliste lesen: %w", stateErr)
	}
	if stateErr == nil && len(state) == 0 {
		return nil, fmt.Errorf("Gespeicherte Wortlistenauswahl ist leer")
	}
	names, err := l.names()
	if err != nil {
		return nil, err
	}
	if errors.Is(stateErr, os.ErrNotExist) && len(names) == 0 {
		if embedded {
			if _, err := loadEntriesData(initial, initialData); err != nil {
				return nil, fmt.Errorf("Erste Wortliste laden: %w", err)
			}
		} else if _, err := Load(initial, metadata); err != nil {
			return nil, fmt.Errorf("Erste Wortliste laden: %w", err)
		}
		if edited != "" {
			if _, err := LoadEntries(edited); err != nil {
				return nil, fmt.Errorf("Bearbeitete Wortliste laden: %w", err)
			}
		}
		marker, err := os.OpenFile(initializing, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return nil, fmt.Errorf("Einrichtung markieren: %w", err)
		}
		if err := marker.Close(); err != nil {
			return nil, fmt.Errorf("Einrichtung markieren: %w", err)
		}
		target := filepath.Join(dir, filepath.Base(initial))
		if embedded {
			err = writeNew(initialData, target)
		} else {
			err = copyNew(initial, target)
		}
		if err != nil {
			return nil, err
		}
		if edited != "" {
			tempEditor := &Editor{sourcePath: filepath.Join(dir, filepath.Base(initial))}
			tempEditor.copyPath = strings.TrimSuffix(tempEditor.sourcePath, filepath.Ext(tempEditor.sourcePath)) + "_bearbeitet.csv"
			if err := copyNew(edited, tempEditor.copyPath); err != nil {
				return nil, err
			}
			if err := tempEditor.writeMarker(); err != nil {
				return nil, fmt.Errorf("Kopie markieren: %w", err)
			}
		}
		names, err = l.names()
		if err != nil {
			return nil, err
		}
	}
	name := string(state)
	if len(state) == 0 {
		if len(names) == 0 {
			return nil, fmt.Errorf("Keine Wortliste in %q gefunden", dir)
		}
		name = names[0]
	}
	if _, err := l.selectSource(name); err != nil {
		return nil, err
	}
	if _, err := os.Lstat(initializing); err == nil {
		if err := os.Remove(initializing); err != nil {
			return nil, fmt.Errorf("Einrichtung abschließen: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("Einrichtung prüfen: %w", err)
	}
	return l, nil
}

func copyNew(source, target string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return writeNew(data, target)
}

func writeNew(data []byte, target string) error {
	f, err := os.CreateTemp(filepath.Dir(target), ".wortliste-*.tmp")
	if err != nil {
		return fmt.Errorf("Wortliste %q anlegen: %w", target, err)
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return fmt.Errorf("Wortliste schreiben: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return fmt.Errorf("Wortliste synchronisieren: %w", err)
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Link(f.Name(), target); err != nil {
		return fmt.Errorf("Wortliste %q anlegen: %w", target, err)
	}
	return nil
}

func (l *Library) names() ([]string, error) {
	files, err := os.ReadDir(l.dir)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, file := range files {
		ext := strings.ToLower(filepath.Ext(file.Name()))
		if !file.Type().IsRegular() || (ext != ".csv" && ext != ".json") {
			continue
		}
		if _, err := os.Lstat(filepath.Join(l.dir, file.Name()+".wortwiese")); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		names = append(names, file.Name())
	}
	return names, nil
}

func (l *Library) Sources() (Sources, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	names, err := l.names()
	if err != nil {
		return Sources{}, err
	}
	snapshot, err := l.snapshot()
	if err != nil {
		return Sources{}, err
	}
	result := Sources{Directory: l.dir, Names: names, Active: l.active, Revision: snapshot.Revision}
	if l.external != nil {
		result.Active = "__external__"
		result.ExternalName = l.external.SourcePath
	}
	return result, nil
}

func (l *Library) selectSource(name string) (Snapshot, error) {
	names, err := l.names()
	if err != nil {
		return Snapshot{}, err
	}
	found := false
	for _, item := range names {
		if item == name {
			found = true
			break
		}
	}
	if !found {
		return Snapshot{}, fmt.Errorf("%w: Wortliste %q nicht gefunden", ErrEditInvalid, name)
	}
	editor, err := NewEditor(filepath.Join(l.dir, name), "")
	if err != nil {
		return Snapshot{}, fmt.Errorf("%w: %v", ErrEditInvalid, err)
	}
	snapshot, err := editor.Snapshot()
	if err != nil {
		return Snapshot{}, err
	}
	tmp, err := os.CreateTemp(l.dir, ".auswahl-*.tmp")
	if err != nil {
		return Snapshot{}, err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(name); err != nil {
		tmp.Close()
		return Snapshot{}, err
	}
	if err := tmp.Close(); err != nil {
		return Snapshot{}, err
	}
	if err := os.Rename(tmp.Name(), filepath.Join(l.dir, ".aktive-wortliste")); err != nil {
		return Snapshot{}, err
	}
	l.active, l.editor = name, editor
	l.external = nil
	return snapshot, nil
}

func (l *Library) Select(name, revision string) (Snapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	current, err := l.snapshot()
	if err != nil {
		return Snapshot{}, err
	}
	if current.Revision != revision {
		return Snapshot{}, ErrEditConflict
	}
	return l.selectSource(name)
}

func (l *Library) Snapshot() (Snapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.snapshot()
}

func (l *Library) snapshot() (Snapshot, error) {
	if l.external != nil {
		snapshot := *l.external
		snapshot.Entries = append([]Entry(nil), snapshot.Entries...)
		return snapshot, nil
	}
	return l.editor.Snapshot()
}

func (l *Library) Save(revision string, entries []Entry) (Snapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.external != nil {
		return Snapshot{}, fmt.Errorf("%w: Bitte die Datei über den Speicherdialog speichern", ErrEditInvalid)
	}
	return l.editor.Save(revision, entries)
}

func (l *Library) Prepare(revision string, entries []Entry) ([]byte, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	snapshot, err := l.snapshot()
	if err != nil {
		return nil, err
	}
	if revision == "" || revision != snapshot.Revision {
		return nil, ErrEditConflict
	}
	return prepareChanges(snapshot, entries)
}

func (l *Library) OpenExternal(revision, name string, data []byte) (Snapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	current, err := l.snapshot()
	if err != nil {
		return Snapshot{}, err
	}
	if revision == "" || revision != current.Revision {
		return Snapshot{}, ErrEditConflict
	}
	if name == "" || filepath.Base(name) != name || strings.ContainsAny(name, `/\`) {
		return Snapshot{}, fmt.Errorf("%w: Ungültiger Dateiname", ErrEditInvalid)
	}
	entries, err := loadEntriesData(name, data)
	if err != nil {
		return Snapshot{}, fmt.Errorf("%w: %v", ErrEditInvalid, err)
	}
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return Snapshot{}, err
	}
	snapshot := Snapshot{
		Entries: entries, Revision: hex.EncodeToString(token[:]), SourcePath: name,
		ActivePath: name, CopyName: strings.TrimSuffix(name, filepath.Ext(name)) + "_bearbeitet.csv",
		path: name, data: append([]byte(nil), data...),
	}
	l.external = &snapshot
	return snapshot, nil
}
