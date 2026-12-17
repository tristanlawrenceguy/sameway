package server_test

// A link to a project that an agent puts on Home through the API shows
// there by its label. Finding 1371 said it did not; it does, and did
// before the finding: this holds it true.

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/render/htmltest"
)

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
		t.Errorf("Home page should show \"My Project\" as visible text;\nvisible text:\n%s", truncate(text))
	}
}
