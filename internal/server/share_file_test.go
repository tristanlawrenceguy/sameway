package server_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// fileNamed waits for a file of that name to be kept whole.
func fileNamed(t *testing.T, a *app.App, name string) *store.Record {
	t.Helper()
	for i := 0; i < 200; i++ {
		recs, _ := a.Store.List("file", store.ListOptions{})
		for _, r := range recs {
			if r.Fields["name"] == name && r.Fields["status"] == "ready" {
				return r
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no file %s was kept", name)
	return nil
}

// A link to a file, shared, is kept as the file it is, byte for byte,
// under the name the site gives it, and not as a note; a page is still a
// note.
func TestASharedLinkToAFileIsKeptAsTheFile(t *testing.T) {
	t.Parallel()
	sound := "ID3 pretend sound, kept exactly as it came \x00\x01\x02"
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dl" {
			w.Header().Set("Content-Type", "audio/mpeg")
			w.Header().Set("Content-Disposition", `attachment; filename="Low Tide.mp3"`)
			w.Write([]byte(sound))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(pancakes))
	}))
	defer site.Close()
	a, h := newAppWith(t, app.Options{Pages: site.Client()})

	res := postForm(t, h, "/share", url.Values{"url": {site.URL + "/dl"}})
	if res.Code != http.StatusSeeOther || countNotes(t, a) != 0 {
		t.Fatalf("a file is not made a note: %d, %d notes", res.Code, countNotes(t, a))
	}
	rec := fileNamed(t, a, "Low Tide.mp3")
	kept, err := os.ReadFile(filepath.Join(a.Workspace.FilesDir(), rec.Fields["path"].(string)))
	if err != nil || string(kept) != sound || rec.Fields["kind"] != "audio" {
		t.Errorf("it is kept as it came: %q %v %v", kept, err, rec.Fields["kind"])
	}
	postForm(t, h, "/share", url.Values{"url": {site.URL + "/recipe"}})
	if countNotes(t, a) != 1 {
		t.Error("a page shared is still a note")
	}
}

// The assistant asks before it fetches a file from an address, showing
// the address whole; yes fetches it, and nothing is fetched before.
func TestTheAssistantAsksBeforeFetchingAFile(t *testing.T) {
	t.Parallel()
	var asked int
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("minutes of the meeting"))
	}))
	defer site.Close()
	a, _ := newAppWith(t, app.Options{Pages: site.Client()})
	link := site.URL + "/papers/minutes.txt?key=abc"
	a.Chat.Provider = &scripted{steps: []*llm.Response{
		{ToolCalls: []llm.ToolCall{{ID: "1", Name: "keep_link", Args: []byte(`{"url":"` + link + `"}`)}}},
		{Text: "I have asked you first."},
	}}
	if _, err := a.Chat.Send(t.Context(), "Keep "+link); err != nil {
		t.Fatal(err)
	}
	ps := a.Chat.Proposals()
	if len(ps) != 1 || asked != 0 {
		t.Fatalf("it asks first, and fetches nothing: %d questions, %d fetches", len(ps), asked)
	}
	if detail, _ := ps[0].Fields["detail"].(string); !strings.Contains(detail, link) {
		t.Errorf("the question shows the address whole: %q", detail)
	}
	if err := a.Chat.Accept(ps[0].ID); err != nil {
		t.Fatal(err)
	}
	fileNamed(t, a, "minutes.txt")
}
