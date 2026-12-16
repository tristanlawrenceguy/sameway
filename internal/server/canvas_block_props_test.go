package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/render/htmltest"
)

// TestCanvasLinkBlockRendersWhenPropsIsMapStringAny creates a link block with
// props as map[string]any (the normal API path) and verifies it renders
// correctly on the Home page. This ensures the fix does not break existing behavior.
func TestCanvasLinkBlockRendersWhenPropsIsMapStringAny(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var proj struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/project", map[string]any{"title": "API Project"}), &proj)

	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "link",
		"props":     map[string]any{"href": "/t/project/" + proj.ID, "label": "API Project"},
		"canvas":    "",
		"span":      6,
		"position":  1,
	}), http.StatusCreated)

	rec := get(t, h, "/")
	doc := parse(t, rec)

	text := htmltest.VisibleText(doc.Root)
	if !strings.Contains(text, "API Project") {
		t.Errorf("Home page should show \"API Project\" as visible text;\nvisible text:\n%s", truncate(text))
	}
}

// TestCanvasLinkBlockRendersWhenPropsIsJSONString creates a link block with
// normal map[string]any props, then mutates the SQLite row so that props
// arrives as a raw JSON-encoded string (simulating file import / sync from
// another computer). GET / should still render the link block's label text.
func TestCanvasLinkBlockRendersWhenPropsIsJSONString(t *testing.T) {
	t.Parallel()

	a, h := newApp(t)

	var proj struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/project", map[string]any{"title": "Synced Project"}), &proj)

	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "link",
		"props":     map[string]any{"href": "/t/project/" + proj.ID, "label": "Synced Project"},
		"canvas":    "",
		"span":      6,
		"position":  1,
	}), http.StatusCreated)

	var spacer struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "heading",
		"props":     map[string]any{"text": "Spacer"},
	}), &spacer)

	// Delete the spacer via its canvas page action (the only server-side delete for blocks).
	postForm(t, h, "/canvas/"+spacer.ID+"/delete", nil)

	// Mutate the props column to be a raw JSON string instead of map[string]any.
	raw := `{"href":"/t/project/` + proj.ID + `","label":"Synced Project"}`
	a.Store.DB().Exec(`UPDATE block SET props = ? WHERE id IN (SELECT id FROM block WHERE component = 'link')`, raw)

	rec := get(t, h, "/")
	doc := parse(t, rec)

	text := htmltest.VisibleText(doc.Root)
	if !strings.Contains(text, "Synced Project") {
		t.Errorf("Home page should show \"Synced Project\" as visible text;\nvisible text:\n%s", truncate(text))
	}
}
