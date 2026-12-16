package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/render/htmltest"
)

// TestCanvasDeleteWithJSONStringProps removes a link block whose props are
// stored as a JSON-encoded string in the database. The removal receipt should
// still include a meaningful summary of what was removed, not just "is removed."
// This covers the line-278 path in canvasDelete where rec.Fields["props"]
// may be a JSON string rather than map[string]any. Acceptance item 2.
func TestCanvasDeleteWithJSONStringProps(t *testing.T) {
	t.Parallel()

	a, h := newApp(t)

	// Create a heading block so it appears on Home with something to remove.
	var head struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "heading",
		"props":     map[string]any{"text": "My Section"},
	}), &head)

	// Mutate the heading's props to be a JSON string.
	raw := `{"text":"My Section"}`
	a.Store.DB().Exec(`UPDATE block SET props = ? WHERE id = ?`, raw, head.ID)

	// Remove it via the canvas delete action.
	rec := postForm(t, h, "/canvas/"+head.ID+"/delete", nil)
	wantStatus(t, rec, http.StatusSeeOther)

	// Follow the redirect to get the receipt page and check its visible text.
	page := after(t, h, rec)
	doc := parse(t, page)
	text := htmltest.VisibleText(doc.Root)
	if !strings.Contains(text, "My Section") {
		t.Errorf("receipt should say \"My Section is removed.\" when props are JSON string;\nvisible text:\n%s", truncate(text))
	}
}
