package server_test

// Search results for undated types use ordinal disambiguation ("first of 2")
// rather than timestamp-based parenthetical suffixes. Acceptance item 3 of
// task 0349 (backlog 1051).

import (
	"net/http"
	"strings"
	"testing"
)

// TestSearchResultTwinsUseOrdinalDisambiguation verifies that when three notes
// with the same title appear in search results, they are told apart by ordinal
// labels ("first of 3") rather than "(added …)" timestamp suffixes. The ordinal
// context is embedded in a visually-hidden span so screen readers hear it as
// part of the accessible name but the visible text stays clean. Acceptance 3.
func TestSearchResultTwinsUseOrdinalDisambiguation(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)
	for range 3 {
		wantStatus(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
			"title": "Dentist appointment",
		}), http.StatusCreated)
	}

	page := get(t, h, "/search?q=Dentist")
	body := page.Body.String()

	// The search results page should contain ordinal disambiguation in the
	// visually-hidden spans: "first of 3", "second of 3", "third of 3".
	for _, w := range []string{"first of 3)", "second of 3)", "third of 3)"} {
		if !strings.Contains(body, w) {
			t.Errorf("search results should show ordinal disambiguation %q in a visually-hidden span; got body: %.1000s", w, body)
		}
	}

	// No "(added …)" timestamp suffix should appear anywhere on the page.
	if strings.Contains(body, "(added ") {
		t.Fatalf("the search results page contains '(added …)' which is an internal timestamp leaked into user-facing text; duplicate titles should use ordinal labels like 'first of 3', not raw timestamps")
	}

	// No bare <time> element in the result cards — dates on list rows are
	// handled by facts(), and search results do not show timestamps at all.
	if strings.Contains(body, "<time ") {
		t.Errorf("search result cards should not contain a bare <time> element; got body: %.1000s", body)
	}
}
