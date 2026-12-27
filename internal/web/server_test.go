package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/exercises"
	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/selection"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func testServer(t *testing.T, entries []vocabulary.Entry, settings layout.Settings) http.Handler {
	t.Helper()
	font, err := os.ReadFile(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(entries, font, settings, nil)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func request(t *testing.T, handler http.Handler, method, path, body, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func TestVocabularyAndAssets(t *testing.T) {
	entries := []vocabulary.Entry{{ID: "a", Word: "Äpfel", Kind: "word"}}
	handler := testServer(t, entries, layout.DefaultSettings())
	response := request(t, handler, "GET", "/api/vocabulary", "", "")
	var got []vocabulary.Entry
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &got) != nil ||
		len(got) != 1 || got[0] != entries[0] {
		t.Fatalf("unexpected vocabulary response: %d %q", response.Code, response.Body.String())
	}
	for _, path := range []string{"/", "/static/css/app.css", "/static/js/app.js", "/static/js/cards.js", "/static/js/vendor/pdf.min.mjs", "/static/js/vendor/pdf.worker.min.mjs"} {
		response = request(t, handler, "GET", path, "", "")
		if response.Code != http.StatusOK || response.Body.Len() == 0 {
			t.Errorf("%s: %d %q", path, response.Code, response.Body.String())
		}
	}
	if response := request(t, handler, "GET", "/unknown", "", ""); response.Code != http.StatusNotFound {
		t.Fatalf("unknown path: %d", response.Code)
	}
}

func TestPreviewValidation(t *testing.T) {
	handler := testServer(t, []vocabulary.Entry{{ID: "a", Word: "Haus"}}, layout.DefaultSettings())
	tests := []struct {
		body, contentType string
		status            int
		message           string
	}{
		{`{"ids":[]}`, "application/json", 400, "mindestens ein Wort"},
		{`{"ids":["missing"]}`, "application/json", 400, "unbekannte"},
		{`{"ids":["a"],"seed":"nicht-zahl"}`, "application/json", 400, "Seed"},
		{`{"ids":["a"],"letter_case":"none"}`, "application/json", 400, "Großbuchstaben"},
		{`{"ids":["a"],"word_case":"bad"}`, "application/json", 400, "Schreibweise"},
		{`{"ids":["a"],"letter_spacing":"bad"}`, "application/json", 400, "Buchstabenabstand"},
		{`{"ids":["a"],"mode":"bad"}`, "application/json", 400, "Ausgabevariante"},
		{`{"ids":["a"],"mode":"grid","grid_size":"bad"}`, "application/json", 400, "Kästchengröße"},
		{`{"ids":["a"],"extra":1}`, "application/json", 400, "Ungültige"},
		{`{"ids":["a"]} {}`, "application/json", 400, "Ungültige"},
		{`{"ids":["a"]}`, "text/plain", 415, "JSON"},
		{`{"ids":["a"]}`, "application/json-malicious", 415, "JSON"},
		{`{"ids":["` + strings.Repeat("x", 70<<10) + `"]}`, "application/json", 413, "zu groß"},
	}

	for _, test := range tests {
		response := request(t, handler, "POST", "/api/preview", test.body, test.contentType)
		if response.Code != test.status || !strings.Contains(response.Body.String(), test.message) {
			t.Errorf("got %d %q; want %d containing %q", response.Code, response.Body.String(), test.status, test.message)
		}
	}
}

func TestGridPreview(t *testing.T) {
	settings := layout.DefaultSettings()
	settings.HeaderText = "Name: __________________   Datum: __________"
	settings.HeaderHeightMM = 12 + settings.LineSpacingMM
	handler := testServer(t, []vocabulary.Entry{{ID: "a", Word: "Äpfel"}, {ID: "b", Word: "Haus"}}, settings)
	for _, size := range []string{"normal", "wide", "extra_wide"} {
		for _, show := range []bool{false, true} {
			body := fmt.Sprintf(`{"ids":["a","b"],"mode":"grid","grid_size":%q,"show_words":%t,"seed":"42","reshuffle":false}`, size, show)
			first := request(t, handler, "POST", "/api/preview", body, "application/json")
			second := request(t, handler, "POST", "/api/preview", body, "application/json")
			if first.Code != http.StatusOK || !bytes.HasPrefix(first.Body.Bytes(), []byte("%PDF-")) ||
				first.Header().Get("X-Wortwiese-Seed") != "42" {
				t.Fatalf("%s list=%t: %d %q", size, show, first.Code, first.Body.String())
			}
			if !bytes.Equal(first.Body.Bytes(), second.Body.Bytes()) {
				t.Fatalf("%s list=%t: PDF must be reproducible", size, show)
			}
		}
	}
}

func TestSearchPreviewWordList(t *testing.T) {
	handler := testServer(t, []vocabulary.Entry{{ID: "a", Word: "Haus"}}, layout.DefaultSettings())
	body := `{"ids":["a"],"seed":"42","reshuffle":false,"word_case":"upper","letter_case":"lower","letter_spacing":"wide"`
	original := request(t, handler, "POST", "/api/preview", body+`}`, "application/json")
	without := request(t, handler, "POST", "/api/preview", body+`,"show_words":false}`, "application/json")
	with := request(t, handler, "POST", "/api/preview", body+`,"show_words":true}`, "application/json")
	if original.Code != http.StatusOK || without.Code != http.StatusOK || with.Code != http.StatusOK {
		t.Fatalf("preview status: %d / %d / %d: %s", original.Code, without.Code, with.Code, with.Body.String())
	}
	if !bytes.Equal(original.Body.Bytes(), without.Body.Bytes()) || bytes.Equal(original.Body.Bytes(), with.Body.Bytes()) {
		t.Fatal("word list must be optional and preserve the original default")
	}
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	path := filepath.Join(t.TempDir(), "preview.pdf")
	if err := os.WriteFile(path, with.Body.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	text, err := exec.Command("pdftotext", "-enc", "UTF-8", "-raw", path, "-").CombinedOutput()
	if err != nil {
		t.Fatalf("pdftotext: %v: %s", err, text)
	}
	if strings.Count(string(text), "HAUS") != 2 {
		t.Fatalf("expected the uppercase word in both the search and list: %q", text)
	}
}

func TestPreviewLetterSpacing(t *testing.T) {
	handler := testServer(t, []vocabulary.Entry{{ID: "a", Word: "Haus"}}, layout.DefaultSettings())
	pdfs := make(map[string][]byte)
	for _, mode := range []string{"", "normal", "tight", "wide", "extra_wide"} {
		body := fmt.Sprintf(`{"ids":["a"],"seed":"42","reshuffle":false,"letter_spacing":%q}`, mode)
		response := request(t, handler, "POST", "/api/preview", body, "application/json")
		if response.Code != http.StatusOK || response.Header().Get("X-Wortwiese-Seed") != "42" {
			t.Fatalf("%s: %d %q", mode, response.Code, response.Body.String())
		}
		pdfs[mode] = response.Body.Bytes()
	}
	if !bytes.Equal(pdfs[""], pdfs["normal"]) {
		t.Fatal("missing spacing must preserve normal output")
	}
	if bytes.Equal(pdfs["tight"], pdfs["normal"]) || bytes.Equal(pdfs["wide"], pdfs["normal"]) {
		t.Fatal("spacing must change the PDF")
	}
	if bytes.Equal(pdfs["extra_wide"], pdfs["wide"]) {
		t.Fatal("extra wide spacing must change the PDF")
	}
}

func TestPreviewPDFAndReshuffle(t *testing.T) {
	entries := []vocabulary.Entry{{ID: "a", Word: "Haus"}, {ID: "b", Word: "Baum"}, {ID: "c", Word: "Katze"}}
	handler := testServer(t, entries, layout.DefaultSettings())
	response := request(t, handler, "POST", "/api/preview", `{"ids":["a","b"]}`, "application/json")
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/pdf" ||
		!bytes.HasPrefix(response.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("unexpected preview: %d %q", response.Code, response.Body.String())
	}
	firstSeed, err := strconv.ParseInt(response.Header().Get("X-Wortwiese-Seed"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	same := request(t, handler, "POST", "/api/preview", fmt.Sprintf(`{"ids":["a","b"],"seed":"%d","reshuffle":false,"letter_case":"upper"}`, firstSeed), "application/json")
	if same.Code != http.StatusOK || same.Header().Get("X-Wortwiese-Seed") != strconv.FormatInt(firstSeed, 10) {
		t.Fatalf("changing letter case should preserve seed: %d %q", same.Code, same.Body.String())
	}
	if _, err := exec.LookPath("pdftotext"); err == nil {
		path := filepath.Join(t.TempDir(), "preview.pdf")
		if err := os.WriteFile(path, response.Body.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		text, err := exec.Command("pdftotext", "-enc", "UTF-8", "-raw", path, "-").CombinedOutput()
		if err != nil {
			t.Fatalf("pdftotext: %v: %s", err, text)
		}
		if !bytes.Contains(text, []byte("Haus")) || !bytes.Contains(text, []byte("Baum")) || bytes.Contains(text, []byte("Katze")) {
			t.Fatalf("unexpected selected words: %s", text)
		}
	}
	next := request(t, handler, "POST", "/api/preview", fmt.Sprintf(`{"ids":["a","b"],"seed":"%d"}`, firstSeed), "application/json")
	if next.Code != http.StatusOK {
		t.Fatalf("reshuffle: %d %q", next.Code, next.Body.String())
	}
	nextSeed, err := strconv.ParseInt(next.Header().Get("X-Wortwiese-Seed"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := selection.New(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := selected.Set([]string{"a", "b"}, true); err != nil {
		t.Fatal(err)
	}
	first, err := exercises.Generate(selected, firstSeed)
	if err != nil {
		t.Fatal(err)
	}
	second, err := exercises.Generate(selected, nextSeed)
	if err != nil {
		t.Fatal(err)
	}
	if first.Order()[0] == second.Order()[0] {
		t.Fatal("reshuffling two words must change their order")
	}
}

func TestPreviewRejectsOverflow(t *testing.T) {
	entries := make([]vocabulary.Entry, 80)
	ids := make([]string, len(entries))
	for i := range entries {
		entries[i] = vocabulary.Entry{ID: fmt.Sprint(i), Word: "Beispielwort"}
		ids[i] = entries[i].ID
	}
	body, err := json.Marshal(struct {
		IDs []string `json:"ids"`
	}{ids})
	if err != nil {
		t.Fatal(err)
	}
	response := request(t, testServer(t, entries, layout.DefaultSettings()), "POST", "/api/preview", string(body), "application/json")
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "weniger Wörter") {
		t.Fatalf("expected one-page error, got %d %q", response.Code, response.Body.String())
	}
}

func TestPreviewLetterCases(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}

	handler := testServer(t, []vocabulary.Entry{{ID: "a", Word: "Haus"}}, layout.DefaultSettings())
	for _, mode := range []string{"lower", "upper", "both"} {
		t.Run(mode, func(t *testing.T) {
			body := fmt.Sprintf(`{"ids":["a"],"seed":"42","reshuffle":false,"letter_case":%q}`, mode)
			response := request(t, handler, "POST", "/api/preview", body, "application/json")
			if response.Code != http.StatusOK {
				t.Fatalf("preview: %d %q", response.Code, response.Body.String())
			}
			path := filepath.Join(t.TempDir(), "preview.pdf")
			if err := os.WriteFile(path, response.Body.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			text, err := exec.Command("pdftotext", "-enc", "UTF-8", "-raw", path, "-").CombinedOutput()
			if err != nil {
				t.Fatalf("pdftotext: %v: %s", err, text)
			}
			content := strings.Join(strings.Fields(string(text)), "")
			if !strings.HasPrefix(content, "Haus") {
				t.Fatalf("word missing: %q", content)
			}
			filler := strings.TrimPrefix(content, "Haus")
			if filler == "" {
				t.Fatal("missing filler")
			}
			hasLower := strings.ContainsAny(filler, "abcdefghijklmnopqrstuvwxyz")
			hasUpper := strings.ContainsAny(filler, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
			if mode == "lower" && (!hasLower || hasUpper) ||
				mode == "upper" && (!hasUpper || hasLower) ||
				mode == "both" && (!hasLower || !hasUpper) {
				t.Fatalf("unexpected %s filler: %q", mode, filler)
			}
		})
	}
}

func TestPreviewWordCases(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext not installed")
	}
	entries := []vocabulary.Entry{{ID: "a", Word: "Straße", Kind: "word"}, {ID: "b", Word: "ÄPFEL", Kind: "word"}}
	handler := testServer(t, entries, layout.DefaultSettings())
	for _, tt := range []struct {
		id, mode, want string
	}{
		{"a", "original", "Straße"},
		{"a", "upper", "STRASSE"},
		{"a", "lower", "straße"},
		{"b", "lower", "äpfel"},
		{"b", "original", "ÄPFEL"},
	} {
		t.Run(tt.id+"/"+tt.mode, func(t *testing.T) {
			body := fmt.Sprintf(`{"ids":[%q],"seed":"42","reshuffle":false,"word_case":%q}`, tt.id, tt.mode)
			response := request(t, handler, "POST", "/api/preview", body, "application/json")
			if response.Code != http.StatusOK {
				t.Fatalf("preview: %d %q", response.Code, response.Body.String())
			}
			path := filepath.Join(t.TempDir(), "preview.pdf")
			if err := os.WriteFile(path, response.Body.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			text, err := exec.Command("pdftotext", "-enc", "UTF-8", "-raw", path, "-").CombinedOutput()
			if err != nil {
				t.Fatalf("pdftotext: %v: %s", err, text)
			}
			content := strings.Join(strings.Fields(string(text)), "")
			if !strings.HasPrefix(content, tt.want) {
				t.Fatalf("got %q, want prefix %q", content, tt.want)
			}
		})
	}
	response := request(t, handler, "GET", "/api/vocabulary", "", "")
	var got []vocabulary.Entry
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(entries) || got[0] != entries[0] || got[1] != entries[1] {
		t.Fatalf("vocabulary was modified: %+v", got)
	}
}
