package server_test

// TestProjectLinkOnHome checks that a project home-entry link block renders
// as visible text on the Home page. A link block with component="link" and
// props.label set to the project title should appear in the page's visible
// text when GET / is called. This covers backlog #1371: project home-entry
// link blocks not rendering on Home despite being in the database.

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/render/htmltest"
)

// TestProjectLinkOnHome creates a project via the API, then creates a link
// block on the home canvas pointing to it, and asserts that the project title
// appears as visible text on the Home page (/). This either fails (confirming
// bug #1371 — the link does not render visibly) or passes (the bug was fixed).
func TestProjectLinkOnHome(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	// 1. Create a project via POST /api/project.
	var proj struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/project", map[string]any{"title": "My Project"}), &proj)

	// 2. Create a link block on the home canvas (canvas="") pointing to it.
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "link",
		"props":     map[string]any{"href": "/t/project/" + proj.ID, "label": "My Project"},
		"canvas":    "",
		"span":      6,
		"position":  1,
	}), http.StatusCreated)

	// 3. GET the Home page and parse it.
	rec := get(t, h, "/")
	doc := parse(t, rec)

	// 4. Assert that "My Project" appears in visible text.
	text := htmltest.VisibleText(doc.Root)
	if !strings.Contains(text, "My Project") {
		t.Errorf("Home page should show \"My Project\" as visible text (backlog #1371);\nvisible text:\n%s", truncate(text))
	}
}
