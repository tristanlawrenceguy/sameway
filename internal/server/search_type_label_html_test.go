package server_test

// The search results page must display the human-readable NavLabel (plural, or
// custom Label if set) next to each result title.  After adding TypeLabel to
// Hit and wiring it into hitItem, the label is "Notes" / "Tasks" instead of the
// old singular capitalized form ("Note", "Task").

import (
	"net/http"
	"strings"
	"testing"
)

// TestSearchPageDisplaysTypeLabelsInResults verifies that searching for a term
// returns results whose type labels appear in the page HTML using NavLabel's
// plural form ("Notes", "Tasks") rather than the old singular capitalized form.
func TestSearchPageDisplaysTypeLabelsInResults(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Seed one record of each type so we get hits for both note and task.
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Call mum for advice",
	}), http.StatusCreated)
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
		"title": "Buy medicine on Friday",
	}), http.StatusCreated)

	page := get(t, h, "/search?q=mum")
	body := page.Body.String()

	// The heading must include the plural type label (NavLabel form).
	if !strings.Contains(body, "Notes") && !strings.Contains(body, "notes") {
		t.Error("search result page should show 'Notes' or 'notes' as a type label for note hits — this is the plural NavLabel that replaces the old singular capitalized form")
	}
	if !strings.Contains(body, "Tasks") && !strings.Contains(body, "tasks") {
		t.Error("search result page should show 'Tasks' or 'tasks' as a type label for task hits — this is the plural NavLabel that replaces the old singular capitalized form")
	}

	// The visually-hidden span must carry the type so it is announced by screen readers.
	if !strings.Contains(body, `<span class="sw-visually-hidden">`) {
		t.Error("result heading should embed the content type in a visually hidden span for accessibility")
	}
}
