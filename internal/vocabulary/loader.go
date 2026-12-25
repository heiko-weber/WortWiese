package vocabulary

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

var validID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

func Load(dataPath, metadataPath string) (Vocabulary, error) {
	entries, err := LoadEntries(dataPath)
	if err != nil {
		return Vocabulary{}, err
	}

	metadata := Metadata{}
	if metadataPath != "" {
		metadata, err = LoadMetadata(metadataPath)
		if err != nil {
			return Vocabulary{}, err
		}
		if metadata.Reference && metadata.ReferenceCount != 100 {
			return Vocabulary{}, &LoadError{
				Path:  metadataPath,
				Field: "reference_count",
				Err:   fmt.Errorf("reference list must declare exactly 100 entries, got %d", metadata.ReferenceCount),
			}
		}
	}

	if metadata.EntryCount == 0 {
		metadata.EntryCount = len(entries)
	} else if metadata.Reference {
		if metadata.EntryCount != len(entries) {
			return Vocabulary{}, &LoadError{
				Path:  metadataPath,
				Field: "entry_count",
				Err:   fmt.Errorf("metadata declares %d entries, data contains %d", metadata.EntryCount, len(entries)),
			}
		}
	}
	if metadata.Reference && len(entries) != 100 {
		return Vocabulary{}, &LoadError{
			Path:  dataPath,
			Field: "entries",
			Err:   fmt.Errorf("reference list must contain exactly 100 entries, got %d", len(entries)),
		}
	}
	return Vocabulary{Entries: entries, Metadata: metadata}, nil
}

func LoadEntries(path string) ([]Entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &LoadError{Path: path, Err: err}
	}
	return loadEntriesData(path, data)
}

func loadEntriesData(path string, data []byte) ([]Entry, error) {
	if !utf8.Valid(data) {
		return nil, &LoadError{Path: path, Field: "file", Err: errors.New("file is not valid UTF-8")}
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})

	switch strings.ToLower(filepath.Ext(path)) {
	case ".csv":
		return loadCSV(path, data)
	case ".json":
		return loadJSON(path, data)
	default:
		return nil, &LoadError{Path: path, Field: "file", Err: fmt.Errorf("unsupported vocabulary format %q (use .csv or .json)", filepath.Ext(path))}
	}
}

func loadCSV(path string, data []byte) ([]Entry, error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = false

	header, err := reader.Read()
	if err != nil {
		return nil, &LoadError{Path: path, Line: 1, Err: fmt.Errorf("could not read CSV header: %w", err)}
	}
	index := make(map[string]int)
	for i, name := range header {
		index[strings.TrimSpace(name)] = i
	}
	for _, required := range []string{"id", "word", "kind"} {
		if _, ok := index[required]; !ok {
			return nil, &LoadError{Path: path, Line: 1, Field: required, Err: errors.New("required column is missing")}
		}
	}

	var entries []Entry
	line := 1
	for {
		record, readErr := reader.Read()
		line++
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, &LoadError{Path: path, Line: line, Err: fmt.Errorf("invalid CSV row: %w", readErr)}
		}
		if len(record) != len(header) {
			return nil, &LoadError{Path: path, Line: line, Field: "row", Err: fmt.Errorf("has %d columns, header has %d", len(record), len(header))}
		}
		entry := Entry{
			ID:   record[index["id"]],
			Word: record[index["word"]],
			Kind: strings.ToLower(strings.TrimSpace(record[index["kind"]])),
		}
		if err := validateEntry(entry, line); err != nil {
			return nil, &LoadError{Path: path, Line: line, Err: err}
		}
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		return nil, &LoadError{Path: path, Field: "entries", Err: errors.New("list contains no entries")}
	}
	if err := validateUnique(entries); err != nil {
		return nil, &LoadError{Path: path, Err: err}
	}
	return entries, nil
}

func loadJSON(path string, data []byte) ([]Entry, error) {
	var entries []Entry
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		line := 1
		var syntaxErr *json.SyntaxError
		if errors.As(err, &syntaxErr) {
			line = 1 + bytes.Count(data[:min(int(syntaxErr.Offset), len(data))], []byte("\n"))
		}
		return nil, &LoadError{Path: path, Line: line, Err: fmt.Errorf("invalid JSON: %w", err)}
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return nil, &LoadError{Path: path, Line: 1, Err: errors.New("invalid JSON: trailing data after the vocabulary")}
	}
	if len(raw) > 0 && raw[0] == '[' {
		decoder = json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&entries); err != nil {
			return nil, &LoadError{Path: path, Line: 1, Err: fmt.Errorf("invalid JSON entries: %w", err)}
		}
	} else {
		var object struct {
			Entries []Entry `json:"entries"`
		}
		decoder = json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&object); err != nil {
			return nil, &LoadError{Path: path, Line: 1, Err: fmt.Errorf("invalid JSON entries object: %w", err)}
		}
		entries = object.Entries
	}
	if len(entries) == 0 {
		return nil, &LoadError{Path: path, Field: "entries", Err: errors.New("list contains no entries")}
	}
	for i, entry := range entries {
		entry.Kind = strings.ToLower(strings.TrimSpace(entry.Kind))
		line := i + 2
		if err := validateEntry(entry, line); err != nil {
			return nil, &LoadError{Path: path, Line: line, Err: err}
		}
		entries[i] = entry
	}
	if err := validateUnique(entries); err != nil {
		return nil, &LoadError{Path: path, Err: err}
	}
	return entries, nil
}

func validateEntry(entry Entry, line int) error {
	if entry.ID == "" {
		return fmt.Errorf("field \"id\" is empty")
	}
	if !validID.MatchString(entry.ID) {
		return fmt.Errorf("field \"id\": %q is invalid; use letters, digits, underscores or hyphens", entry.ID)
	}
	if strings.TrimSpace(entry.Word) == "" {
		return fmt.Errorf("field \"word\" is empty")
	}
	if entry.Kind != "word" && entry.Kind != "phrase" {
		return fmt.Errorf("field \"kind\": %q is invalid; use \"word\" or \"phrase\"", entry.Kind)
	}
	return nil
}

func validateUnique(entries []Entry) error {
	ids := make(map[string]struct{}, len(entries))
	words := make(map[string]struct{}, len(entries))
	for i, entry := range entries {
		if _, exists := ids[entry.ID]; exists {
			return fmt.Errorf("line %d: duplicate ID %q", i+2, entry.ID)
		}
		ids[entry.ID] = struct{}{}
		if _, exists := words[entry.Word]; exists {
			return fmt.Errorf("line %d: duplicate word %q", i+2, entry.Word)
		}
		words[entry.Word] = struct{}{}
	}
	return nil
}

func LoadMetadata(path string) (Metadata, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Metadata{}, &LoadError{Path: path, Err: err}
	}
	if !utf8.Valid(data) {
		return Metadata{}, &LoadError{Path: path, Field: "file", Err: errors.New("metadata is not valid UTF-8")}
	}
	var metadata Metadata
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&metadata); err != nil {
		line := 1
		var syntaxErr *json.SyntaxError
		if errors.As(err, &syntaxErr) {
			line = 1 + bytes.Count(data[:min(int(syntaxErr.Offset), len(data))], []byte("\n"))
		}
		return Metadata{}, &LoadError{Path: path, Line: line, Err: fmt.Errorf("invalid metadata JSON: %w", err)}
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Metadata{}, &LoadError{Path: path, Line: 1, Err: errors.New("invalid metadata JSON: trailing data")}
	}
	required := []struct {
		name  string
		value string
	}{
		{"source_name", metadata.SourceName},
		{"source_url", metadata.SourceURL},
		{"language", metadata.Language},
		{"version", metadata.Version},
		{"license", metadata.License},
		{"entry_id_schema", metadata.EntryIDSchema},
	}
	for _, field := range required {
		if strings.TrimSpace(field.value) == "" {
			return Metadata{}, &LoadError{Path: path, Field: field.name, Err: errors.New("required metadata field is missing")}
		}
	}
	return metadata, nil
}
