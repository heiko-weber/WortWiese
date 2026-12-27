package web

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"strconv"

	"github.com/heiko-weber/WortWiese/internal/cards"
	"github.com/heiko-weber/WortWiese/internal/rendering"
)

func (s *server) cardPreview(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "text/csv" {
		http.Error(w, "Bitte eine CSV-Datei senden.", http.StatusUnsupportedMediaType)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		requestError(w, err)
		return
	}
	words, err := cards.ReadCSV(bytes.NewReader(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	opts := cards.DefaultOptions()
	query := r.URL.Query()
	for _, field := range []struct {
		name  string
		value *int
	}{{"columns", &opts.Columns}, {"rows", &opts.Rows}} {
		if query.Has(field.name) {
			*field.value, err = strconv.Atoi(query.Get(field.name))
			if err != nil {
				http.Error(w, fmt.Sprintf("Ungültiger Wert für %s.", field.name), http.StatusBadRequest)
				return
			}
		}
	}
	for _, field := range []struct {
		name  string
		value *float64
	}{{"font_size", &opts.FontSize}, {"min_font_size", &opts.MinFontSize}, {"margin", &opts.Margin}, {"line_width", &opts.LineWidth}} {
		if query.Has(field.name) {
			*field.value, err = strconv.ParseFloat(query.Get(field.name), 64)
			if err != nil {
				http.Error(w, fmt.Sprintf("Ungültiger Wert für %s.", field.name), http.StatusBadRequest)
				return
			}
		}
	}
	doc, err := cards.Prepare(words, opts, s.font)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	pdf, err := rendering.CardPDF(doc, s.fontData)
	if err != nil {
		log.Printf("Wortkarten-PDF erstellen: %v", err)
		http.Error(w, "Das Wortkarten-PDF konnte nicht erstellt werden.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Cache-Control", "no-store")
	if _, err := w.Write(pdf); err != nil {
		log.Printf("Wortkarten-PDF senden: %v", err)
	}
}
