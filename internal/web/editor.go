package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"

	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func (s *server) currentVocabulary() ([]vocabulary.Entry, string, error) {
	if s.editor == nil {
		return s.entries, "", nil
	}
	snapshot, err := s.editor.Snapshot()
	if err != nil {
		return nil, "", err
	}
	return snapshot.Entries, snapshot.Revision, nil
}

func (s *server) editVocabulary(w http.ResponseWriter, _ *http.Request) {
	snapshot, err := s.editor.Snapshot()
	if err != nil {
		log.Printf("Wortliste lesen: %v", err)
		http.Error(w, "Die Wortliste konnte nicht gelesen werden.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(snapshot); err != nil {
		log.Printf("Wortliste senden: %v", err)
	}
}

func (s *server) saveVocabulary(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		http.Error(w, "Bitte JSON-Daten senden.", http.StatusUnsupportedMediaType)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request struct {
		Revision string             `json:"revision"`
		Entries  []vocabulary.Entry `json:"entries"`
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
	snapshot, err := s.editor.Save(request.Revision, request.Entries)
	switch {
	case errors.Is(err, vocabulary.ErrEditConflict):
		http.Error(w, "Die Wortliste wurde zwischenzeitlich geändert. Bitte den Editor schließen und erneut öffnen.", http.StatusConflict)
		return
	case errors.Is(err, vocabulary.ErrEditInvalid):
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		log.Printf("Wortliste speichern: %v", err)
		http.Error(w, "Die Wortliste konnte nicht gespeichert werden.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(snapshot); err != nil {
		log.Printf("Gespeicherte Wortliste senden: %v", err)
	}
}
