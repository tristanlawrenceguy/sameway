package api_test

import (
	"net/http"
	"strings"
	"testing"
)

// CanvasHomeEntryLinkRendersAsAnchor checks that a canvas home-entry link block
// renders as a visible <a class="sw-link"> on the canvas page. The block is
// created via POST /api/block with component="link", then GETs the canvas page
// and asserts the HTML contains an anchor with the correct href and label text.
// Acceptance items 1 (canvas links render as anchors) and 3 (visible text matches).
func TestCanvasHomeEntryLinkRendersAsAnchor(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var canvas struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Test Garden Canvas"}), &canvas)

	linkLabel := "My garden plan"
	postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "link",
		"canvas":    canvas.ID,
		"props":     map[string]any{"href": "/c/" + canvas.ID, "label": linkLabel},
	})

	page := get(t, h, "/c/"+canvas.ID).Body.String()
	if !strings.Contains(page, `<a class="sw-link"`) {
		t.Errorf("canvas page: expected <a class=\"sw-link\" in HTML but not found\npage snippet:\n%s", page[:min(500, len(page))])
	}
	if !strings.Contains(page, `href="/c/`+canvas.ID+`"`) {
		t.Errorf("canvas link: expected href=\"/c/%s\" in anchor but not found", canvas.ID)
	}
	if !strings.Contains(page, linkLabel) {
		t.Errorf("canvas link: expected label %q visible in page HTML but not found", linkLabel)
	}
}

// ProjectHomeEntryLinkRendersAsAnchor checks that a project home-entry link block
// renders as a visible <a class="sw-link"> on the Home page. The block is created
// via POST /api/block with component="link" and canvas="", then GETs "/" and asserts
// the HTML contains an anchor with the correct href and label text.
// Acceptance item 2 (project links render as anchors on Home).
func TestProjectHomeEntryLinkRendersAsAnchor(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	linkLabel := "ADHD Week Dump"
	postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "link",
		"canvas":    "",
		"props":     map[string]any{"href": "/t/project/test-project-id", "label": linkLabel},
	})

	page := get(t, h, "/").Body.String()
	if !strings.Contains(page, `<a class="sw-link"`) {
		t.Errorf("home page: expected <a class=\"sw-link\" in HTML but not found\npage snippet:\n%s", page[:min(500, len(page))])
	}
	if !strings.Contains(page, `href="/t/project/test-project-id"`) {
		t.Errorf("project link: expected href=\"/t/project/test-project-id\" in anchor but not found")
	}
	if !strings.Contains(page, linkLabel) {
		t.Errorf("project link: expected label %q visible in page HTML but not found", linkLabel)
	}
}
