package server_test

// Search result cards must not repeat the content-type label as a standalone
// paragraph beneath the heading that already includes it.  That repetition
// is an accessibility bug (backlog 1183): screen readers announce "Note" then
// again " — Note", doubling the noise for no gain.

import (
	"net/http"
	"strings"
	"testing"
)

// TestSearchResultNoDuplicateTypeLabel verifies that a search result card
// does not render a standalone <p class="sw-card__meta"> containing only the
// type label (acceptance item 1). The type remains accessible inside the
// heading via a visually-hidden span (items 2–3).
func TestSearchResultNoDuplicateTypeLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Buy milk and eggs",
	}), http.StatusCreated)

	page := get(t, h, "/search?q=milk")
	body := page.Body.String()

	// The redundant paragraph must not appear: a bare <p class="sw-card__meta">Note</p>
	// duplicates what the heading already says.
	if strings.Contains(body, `<p class="sw-card__meta">Note</p>`) {
		t.Error("search result card must not contain a standalone type-label paragraph; found <p class=\"sw-card__meta\">Note</p> — this is the duplicate that screen readers announce twice")
	}

	// The heading must still include the type label for screen readers.
	if !strings.Contains(body, " — Note") && !strings.Contains(body, " — note") {
		t.Error("search result heading should still include the type label for accessibility (e.g., 'Buy milk and eggs — Note') in a visually hidden span")
	}

	// The visually-hidden span must carry the type so it is announced by screen readers.
	if !strings.Contains(body, `<span class="sw-visually-hidden">`) {
		t.Error("result heading should embed the content type in a visually hidden span for screen-reader accessibility")
	}
}

// TestSearchResultNoDuplicateTypeLabelForDifferentTypes checks that the fix
// works across multiple content types (note, task), not just one.
func TestSearchResultNoDuplicateTypeLabelForDifferentTypes(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Leaky faucet note for Tuesday",
	}), http.StatusCreated)
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
		"title": "Fix the leaky tap",
	}), http.StatusCreated)

	page := get(t, h, "/search?q=leaky")
	body := page.Body.String()

	for _, label := range []string{"Note", "Task"} {
		if strings.Contains(body, `<p class="sw-card__meta">`+label+`</p>`) {
			t.Errorf("result for %s must not have a standalone type-label paragraph; found <p class=\"sw-card__meta\">%s</p>", label, label)
		}
	}

	for _, label := range []string{"Note", "Task"} {
		if !strings.Contains(body, " — "+label) && !strings.Contains(body, " — "+strings.ToLower(label)) {
			t.Errorf("result heading for %s should still include the type in its accessible name (e.g., '… — %s')", label, label)
		}
	}

	if !strings.Contains(page.Body.String(), `<span class="sw-visually-hidden">`) {
		t.Error("search results must embed types in visually hidden spans for screen readers")
	}
}
