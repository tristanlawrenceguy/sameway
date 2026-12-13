package server_test

import (
	"net/http"
	"testing"
)

// A tab's own page is the tab. Its record holds a name and a sort order,
// and a page of those two read as a tab with nothing on it.
func TestATabsRecordPageIsTheTab(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Chapter 5"}), &tab)
	res := get(t, h, "/t/canvas/"+tab.ID)
	if res.Code != http.StatusSeeOther || res.Header().Get("Location") != "/c/"+tab.ID {
		t.Errorf("/t/canvas/<id> answered %d to %q, want 303 to /c/%s", res.Code, res.Header().Get("Location"), tab.ID)
	}
}
