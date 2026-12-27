package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"strconv"

	"github.com/heiko-weber/WortWiese/internal/exercises"
	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/rendering"
	"github.com/heiko-weber/WortWiese/internal/selection"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
	webassets "github.com/heiko-weber/WortWiese/web"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type server struct {
	entries  []vocabulary.Entry
	editor   vocabularyEditor
	fontData []byte
	font     *layout.FontMetrics
	settings layout.Settings
}

type vocabularyEditor interface {
	Snapshot() (vocabulary.Snapshot, error)
	Save(string, []vocabulary.Entry) (vocabulary.Snapshot, error)
}

func New(entries []vocabulary.Entry, fontData []byte, settings layout.Settings, editor vocabularyEditor) (http.Handler, error) {
	if _, err := selection.New(entries); err != nil {
		return nil, err
	}
	font, err := layout.ParseFont(fontData)
	if err != nil {
		return nil, err
	}
	s := &server{
		entries:  append([]vocabulary.Entry(nil), entries...),
		editor:   editor,
		fontData: append([]byte(nil), fontData...),
		font:     font, settings: settings,
	}
	static, err := fs.Sub(webassets.Assets, "static")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFileFS(w, r, webassets.Assets, "templates/index.html")
	})
	mux.HandleFunc("GET /api/vocabulary", s.vocabulary)
	mux.HandleFunc("POST /api/preview", s.preview)
	mux.HandleFunc("POST /api/cards/preview", s.cardPreview)
	if editor != nil {
		mux.HandleFunc("GET /api/vocabulary/editor", s.editVocabulary)
		mux.HandleFunc("PUT /api/vocabulary/editor", s.saveVocabulary)
	}
	if library, ok := editor.(*vocabulary.Library); ok {
		mux.HandleFunc("GET /api/vocabulary/sources", s.sources(library))
		mux.HandleFunc("PUT /api/vocabulary/sources", s.selectSource(library))
		mux.HandleFunc("POST /api/vocabulary/open", s.openFile(library))
		mux.HandleFunc("POST /api/vocabulary/prepare", s.prepareFile(library))
	}
	return mux, nil
}

func (s *server) vocabulary(w http.ResponseWriter, _ *http.Request) {
	entries, revision, err := s.currentVocabulary()
	if err != nil {
		log.Printf("Wortliste lesen: %v", err)
		http.Error(w, "Die Wortliste konnte nicht gelesen werden.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if revision != "" {
		w.Header().Set("X-Wortwiese-Vocabulary-Revision", revision)
	}
	if err := json.NewEncoder(w).Encode(entries); err != nil {
		log.Printf("Wortliste senden: %v", err)
	}
}

func (s *server) preview(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		http.Error(w, "Bitte JSON-Daten senden.", http.StatusUnsupportedMediaType)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request struct {
		IDs           []string `json:"ids"`
		Seed          *string  `json:"seed,omitempty"`
		Reshuffle     *bool    `json:"reshuffle,omitempty"`
		LetterCase    string   `json:"letter_case,omitempty"`
		WordCase      string   `json:"word_case,omitempty"`
		LetterSpacing string   `json:"letter_spacing,omitempty"`
		Revision      string   `json:"revision,omitempty"`
		Mode          string   `json:"mode,omitempty"`
		GridSize      string   `json:"grid_size,omitempty"`
		ShowWords     bool     `json:"show_words,omitempty"`
	}
	if err := decoder.Decode(&request); err != nil {
		requestError(w, err)
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("mehrere JSON-Werte")
		}
		requestError(w, err)
		return
	}
	entries, revision, err := s.currentVocabulary()
	if err != nil {
		log.Printf("Wortliste lesen: %v", err)
		http.Error(w, "Die Wortliste konnte nicht gelesen werden.", http.StatusInternalServerError)
		return
	}
	if request.Revision != "" && request.Revision != revision {
		http.Error(w, "Die Wortliste wurde geändert. Bitte die Seite neu laden.", http.StatusConflict)
		return
	}
	selected, err := selection.New(entries)
	if err != nil {
		log.Printf("Wortauswahl erstellen: %v", err)
		http.Error(w, "Die Wortauswahl konnte nicht erstellt werden.", http.StatusInternalServerError)
		return
	}
	if err := selected.Set(request.IDs, true); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if selected.Count() == 0 {
		http.Error(w, "Bitte mindestens ein Wort auswählen.", http.StatusBadRequest)
		return
	}
	if request.Mode != "" && request.Mode != "search" && request.Mode != "grid" {
		http.Error(w, "Ungültige Ausgabevariante.", http.StatusBadRequest)
		return
	}
	if request.LetterCase == "" {
		request.LetterCase = "lower"
	}
	if request.LetterCase != "lower" && request.LetterCase != "upper" && request.LetterCase != "both" {
		http.Error(w, "Bitte Großbuchstaben, Kleinbuchstaben oder beide auswählen.", http.StatusBadRequest)
		return
	}
	if request.WordCase == "" {
		request.WordCase = "original"
	}
	if request.WordCase != "original" && request.WordCase != "lower" && request.WordCase != "upper" {
		http.Error(w, "Ungültige Schreibweise für Suchwörter.", http.StatusBadRequest)
		return
	}
	settings := s.settings
	switch request.LetterSpacing {
	case "", "normal":
		settings.LetterSpacingMM = 0
	case "tight":
		settings.LetterSpacingMM = -0.5 * 25.4 / 72
	case "wide":
		settings.LetterSpacingMM = 1.0 * 25.4 / 72
	case "extra_wide":
		settings.LetterSpacingMM = 2.0 * 25.4 / 72
	default:
		http.Error(w, "Ungültiger Buchstabenabstand.", http.StatusBadRequest)
		return
	}
	var exercise *exercises.Exercise
	if request.Seed == nil {
		exercise, err = exercises.GenerateRandom(selected)
	} else {
		seed, parseErr := strconv.ParseInt(*request.Seed, 10, 64)
		if parseErr != nil {
			http.Error(w, "Ungültiger Seed.", http.StatusBadRequest)
			return
		}
		exercise, err = exercises.Generate(selected, seed)
		if err == nil && (request.Reshuffle == nil || *request.Reshuffle) {
			exercise, err = exercise.Reshuffle()
		}
	}
	if err != nil {
		log.Printf("Übung mischen: %v", err)
		http.Error(w, "Die Übung konnte nicht gemischt werden.", http.StatusInternalServerError)
		return
	}
	ordered := make([]vocabulary.Entry, 0, selected.Count())
	byID := make(map[string]vocabulary.Entry, len(entries))
	for _, entry := range entries {
		byID[entry.ID] = entry
	}
	var convert cases.Caser
	switch request.WordCase {
	case "lower":
		convert = cases.Lower(language.German)
	case "upper":
		convert = cases.Upper(language.German)
	}
	for _, id := range exercise.Order() {
		entry := byID[id]
		if request.WordCase != "original" {
			entry.Word = convert.String(entry.Word)
		}
		ordered = append(ordered, entry)
	}
	var doc layout.Document
	if request.Mode == "grid" {
		doc, err = layout.ArrangeGrid(ordered, settings, s.font, exercise.Seed(), request.LetterCase, request.GridSize, request.ShowWords)
	} else {
		doc, err = layout.ArrangeFilledSearch(ordered, exercise.Fillers(), settings, s.font, exercise.Seed(), request.LetterCase)
		if err == nil && request.ShowWords {
			doc, err = layout.AppendSearchWordList(doc, ordered, settings, s.font)
		}
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	pdf, err := rendering.PDF(doc, s.fontData)
	if err != nil {
		log.Printf("PDF erstellen: %v", err)
		http.Error(w, "Das PDF konnte nicht erstellt werden.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Wortwiese-Seed", strconv.FormatInt(exercise.Seed(), 10))
	if _, err := w.Write(pdf); err != nil {
		log.Printf("PDF senden: %v", err)
	}
}

func requestError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "Die Anfrage ist zu groß.", http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, "Ungültige Anfrage.", http.StatusBadRequest)
}
