package web

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func TestSwitchVocabularySource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "first.csv")
	if err := os.WriteFile(path, []byte("id,word,kind\n1,Haus,word\n"), 0600); err != nil {
		t.Fatal(err)
	}
	library, err := vocabulary.NewLibrary(filepath.Join(dir, "lists"), path, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lists", "second.csv"), []byte("id,word,kind\n1,Baum,word\n"), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := library.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	font, err := os.ReadFile(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(snapshot.Entries, font, layout.DefaultSettings(), library)
	if err != nil {
		t.Fatal(err)
	}
	response := request(t, handler, "GET", "/api/vocabulary/sources", "", "")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "second.csv") {
		t.Fatalf("sources: %d %q", response.Code, response.Body.String())
	}
	body := fmt.Sprintf(`{"name":"second.csv","revision":%q}`, snapshot.Revision)
	response = request(t, handler, "PUT", "/api/vocabulary/sources", body, "application/json")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Baum") {
		t.Fatalf("switch: %d %q", response.Code, response.Body.String())
	}
	response = request(t, handler, "PUT", "/api/vocabulary/sources", body, "application/json")
	if response.Code != http.StatusConflict {
		t.Fatalf("stale switch: %d %q", response.Code, response.Body.String())
	}
	response = request(t, handler, "POST", "/api/preview", fmt.Sprintf(`{"ids":["1"],"revision":%q}`, snapshot.Revision), "application/json")
	if response.Code != http.StatusConflict {
		t.Fatalf("stale preview: %d %q", response.Code, response.Body.String())
	}
}
