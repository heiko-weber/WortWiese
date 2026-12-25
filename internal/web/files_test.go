package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func TestFileOpenAndPrepare(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "first.csv")
	if err := os.WriteFile(path, []byte("id,word,kind\n1,Haus,word\n"), 0600); err != nil {
		t.Fatal(err)
	}
	library, err := vocabulary.NewLibrary(filepath.Join(dir, "lists"), path, "", "")
	if err != nil {
		t.Fatal(err)
	}
	before, err := library.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	font, err := os.ReadFile(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(before.Entries, font, layout.DefaultSettings(), library)
	if err != nil {
		t.Fatal(err)
	}
	query := url.Values{"name": {"extern.csv"}, "revision": {before.Revision}}
	response := request(t, handler, "POST", "/api/vocabulary/open?"+query.Encode(), "id,word,kind\n2,Wald,word\n", "text/csv")
	var opened vocabulary.Snapshot
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &opened) != nil || opened.Entries[0].Word != "Wald" {
		t.Fatalf("open: %d %q", response.Code, response.Body.String())
	}
	body := fmt.Sprintf(`{"revision":%q,"entries":[{"id":"2","word":"Wiese","kind":"word"}]}`, opened.Revision)
	response = request(t, handler, "POST", "/api/vocabulary/prepare", body, "application/json")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Wiese") {
		t.Fatalf("prepare: %d %q", response.Code, response.Body.String())
	}
	response = request(t, handler, "GET", "/api/vocabulary", "", "")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Wald") || strings.Contains(response.Body.String(), "Wiese") {
		t.Fatalf("prepare changed active list: %d %q", response.Code, response.Body.String())
	}
	response = request(t, handler, "POST", "/api/vocabulary/open?"+query.Encode(), "id,word,kind\n2,Weg,word\n", "text/csv")
	if response.Code != http.StatusConflict {
		t.Fatalf("stale open: %d %q", response.Code, response.Body.String())
	}
}
