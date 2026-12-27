package web

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func TestCardPreview(t *testing.T) {
	handler := testServer(t, []vocabulary.Entry{{ID: "a", Word: "Haus"}}, layout.DefaultSettings())
	for _, test := range []struct {
		name, path, body, contentType string
		status                        int
	}{
		{"valid", "/api/cards/preview", "\ufeff\"Hund, Katze\"\nÄpfel\n", "text/csv", http.StatusOK},
		{"grid options", "/api/cards/preview?columns=1&rows=2&font_size=16&min_font_size=8&margin=5&line_width=0.4", "Haus\nBaum\n", "text/csv", http.StatusOK},
		{"capacity", "/api/cards/preview?columns=1&rows=1", "Haus\nBaum\n", "text/csv", http.StatusBadRequest},
		{"bad option", "/api/cards/preview?columns=0", "Haus", "text/csv", http.StatusBadRequest},
		{"invalid csv", "/api/cards/preview", `"Haus`, "text/csv", http.StatusBadRequest},
		{"wrong type", "/api/cards/preview", "Haus", "application/json", http.StatusUnsupportedMediaType},
		{"too large", "/api/cards/preview", strings.Repeat("a", (1<<20)+1), "text/csv", http.StatusRequestEntityTooLarge},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := request(t, handler, "POST", test.path, test.body, test.contentType)
			if response.Code != test.status {
				t.Fatalf("status %d: %s", response.Code, response.Body.String())
			}
			if test.status == http.StatusOK && (response.Header().Get("Content-Type") != "application/pdf" ||
				!bytes.HasPrefix(response.Body.Bytes(), []byte("%PDF-"))) {
				t.Fatal("expected PDF response")
			}
		})
	}
}
