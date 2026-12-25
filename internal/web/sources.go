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

func (s *server) sources(library *vocabulary.Library) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		sources, err := library.Sources()
		if err != nil {
			log.Printf("Wortlisten lesen: %v", err)
			http.Error(w, "Die Wortlisten konnten nicht gelesen werden.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(sources); err != nil {
			log.Printf("Wortlisten senden: %v", err)
		}
	}
}

func (s *server) selectSource(library *vocabulary.Library) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			http.Error(w, "Bitte JSON-Daten senden.", http.StatusUnsupportedMediaType)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input struct {
			Name     string `json:"name"`
			Revision string `json:"revision"`
		}
		if err := decoder.Decode(&input); err != nil {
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
		snapshot, err := library.Select(input.Name, input.Revision)
		if errors.Is(err, vocabulary.ErrEditConflict) {
			http.Error(w, "Die Wortliste wurde geändert. Bitte die Seite neu laden.", http.StatusConflict)
			return
		}
		if errors.Is(err, vocabulary.ErrEditInvalid) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			log.Printf("Wortliste auswählen: %v", err)
			http.Error(w, "Die Wortliste konnte nicht ausgewählt werden.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(snapshot); err != nil {
			log.Printf("Wortliste senden: %v", err)
		}
	}
}
