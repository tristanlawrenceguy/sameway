package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// A tab's own page is the tab: /c/<id> shows its blocks, not just metadata.
func TestATabsRecordPageIsTheTab(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Chapter 5"}), &tab)
	res := get(t, h, "/c/"+tab.ID)
	if res.Code != http.StatusOK {
		t.Errorf("/c/<id> answered %d, want 200", res.Code)
	}
	// The page should render at least the canvas's content blocks.
	page := res.Body.String()
	if !strings.Contains(page, `data-block-component="chat"`) {
		t.Errorf("/c/%s should render content blocks; got metadata-only page:\n%s", tab.ID, page)
	}
}
