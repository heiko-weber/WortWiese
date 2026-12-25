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

func fileError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, vocabulary.ErrEditConflict):
		http.Error(w, "Die Wortliste wurde geändert. Bitte die Seite neu laden.", http.StatusConflict)
	case errors.Is(err, vocabulary.ErrEditInvalid):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		log.Printf("Wortlistendatei: %v", err)
		http.Error(w, "Die Wortliste konnte nicht verarbeitet werden.", http.StatusInternalServerError)
	}
}

func (s *server) openFile(library *vocabulary.Library) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		data, err := io.ReadAll(r.Body)
		if err != nil {
			requestError(w, err)
			return
		}
		snapshot, err := library.OpenExternal(r.URL.Query().Get("revision"), r.URL.Query().Get("name"), data)
		if err != nil {
			fileError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(snapshot); err != nil {
			log.Printf("Wortliste senden: %v", err)
		}
	}
}

func (s *server) prepareFile(library *vocabulary.Library) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			http.Error(w, "Bitte JSON-Daten senden.", http.StatusUnsupportedMediaType)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input struct {
			Revision string             `json:"revision"`
			Entries  []vocabulary.Entry `json:"entries"`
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
		data, err := library.Prepare(input.Revision, input.Entries)
		if err != nil {
			fileError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if _, err := w.Write(data); err != nil {
			log.Printf("Wortliste senden: %v", err)
		}
	}
}
