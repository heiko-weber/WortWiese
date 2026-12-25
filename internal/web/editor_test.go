package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/heiko-weber/WortWiese/internal/layout"
	"github.com/heiko-weber/WortWiese/internal/vocabulary"
)

func TestVocabularyEditorAndPreview(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.csv")
	original := "id,word,kind\n1,Haus,word\n2,Baum,word\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	editor, err := vocabulary.NewEditor(path, "")
	if err != nil {
		t.Fatal(err)
	}
	font, err := os.ReadFile(filepath.Join("..", "..", "assets", "fonts", "PlaywriteDEGrund-Regular.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	initial, err := editor.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(initial.Entries, font, layout.DefaultSettings(), editor)
	if err != nil {
		t.Fatal(err)
	}
	response := request(t, handler, "GET", "/api/vocabulary/editor", "", "")
	var snapshot vocabulary.Snapshot
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &snapshot) != nil ||
		snapshot.Revision != initial.Revision || snapshot.SourcePath != path || snapshot.ActivePath != path || snapshot.HasCopy {
		t.Fatalf("editor: %d %q", response.Code, response.Body.String())
	}
	body, err := json.Marshal(struct {
		Revision string             `json:"revision"`
		Entries  []vocabulary.Entry `json:"entries"`
	}{snapshot.Revision, []vocabulary.Entry{
		{ID: "1", Word: "Häuser", Kind: "word"},
		{Word: "die Zeit", Kind: "phrase"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	response = request(t, handler, "PUT", "/api/vocabulary/editor", string(body), "application/json")
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &snapshot) != nil || len(snapshot.Entries) != 2 ||
		!snapshot.HasCopy || snapshot.SourcePath != path || snapshot.ActivePath != filepath.Join(filepath.Dir(path), "words_bearbeitet.csv") {
		t.Fatalf("save: %d %q", response.Code, response.Body.String())
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != original {
		t.Fatalf("source changed: %q, %v", data, err)
	}
	response = request(t, handler, "GET", "/api/vocabulary", "", "")
	if response.Code != http.StatusOK || response.Header().Get("X-Wortwiese-Vocabulary-Revision") != snapshot.Revision ||
		!strings.Contains(response.Body.String(), "Häuser") || strings.Contains(response.Body.String(), "Baum") {
		t.Fatalf("active list: %d %q", response.Code, response.Body.String())
	}
	response = request(t, handler, "PUT", "/api/vocabulary/editor", string(body), "application/json")
	if response.Code != http.StatusConflict {
		t.Fatalf("stale save: %d %q", response.Code, response.Body.String())
	}
	response = request(t, handler, "POST", "/api/preview", fmt.Sprintf(`{"ids":["1"],"revision":%q}`, initial.Revision), "application/json")
	if response.Code != http.StatusConflict {
		t.Fatalf("stale preview: %d %q", response.Code, response.Body.String())
	}
	response = request(t, handler, "POST", "/api/preview", fmt.Sprintf(`{"ids":["1",%q],"revision":%q}`, snapshot.Entries[0].ID, snapshot.Revision), "application/json")
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("updated preview: %d %q", response.Code, response.Body.String())
	}
	response = request(t, handler, "POST", "/api/preview", fmt.Sprintf(`{"ids":["2"],"revision":%q}`, snapshot.Revision), "application/json")
	if response.Code != http.StatusBadRequest {
		t.Fatalf("deleted entry: %d %q", response.Code, response.Body.String())
	}
	restarted, err := vocabulary.NewEditor(path, "")
	if err != nil {
		t.Fatal(err)
	}
	afterRestart, err := restarted.Snapshot()
	if err != nil || afterRestart.Revision != snapshot.Revision {
		t.Fatalf("restart: %+v, %v", afterRestart, err)
	}

	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for _, word := range []string{"Weg", "Wald"} {
		wg.Add(1)
		go func(word string) {
			defer wg.Done()
			payload := fmt.Sprintf(`{"revision":%q,"entries":[{"id":"1","word":%q,"kind":"word"}]}`, snapshot.Revision, word)
			statuses <- request(t, handler, "PUT", "/api/vocabulary/editor", payload, "application/json").Code
		}(word)
	}
	wg.Wait()
	close(statuses)
	counts := make(map[int]int)
	for status := range statuses {
		counts[status]++
	}
	if counts[http.StatusOK] != 1 || counts[http.StatusConflict] != 1 {
		t.Fatalf("concurrent saves: %v", counts)
	}
}
