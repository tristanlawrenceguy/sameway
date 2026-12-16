package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// A collection block of events shows the people field as person names,
// not raw database IDs. Acceptance item 1: Home page canvas.
func TestCollectionBlockShowsPersonNamesNotIDs(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	sarah, _ := a.Store.Create("person", map[string]any{"name": "Sarah"})
	_, _ = a.Store.Create("event", map[string]any{
		"title":  "Chess club",
		"starts": "2026-10-05T14:00:00Z",
		"people": []string{sarah.ID},
	})
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "collection", "props": map[string]any{"type": "event", "label": "Events", "show": []string{"people"}},
	}), http.StatusCreated)

	page := get(t, h, "/").Body.String()
	if !strings.Contains(page, "Sarah") || strings.Contains(page, sarah.ID) {
		t.Errorf("the People field should show \"Sarah\" not raw ID %q: %.500s", sarah.ID, page)
	}
}

// A calendar block of events shows the people field as person names,
// not raw database IDs. Acceptance item 1: Home page canvas.
func TestCalendarBlockShowsPersonNamesNotIDs(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	mum, _ := a.Store.Create("person", map[string]any{"name": "Mum"})
	_, _ = a.Store.Create("event", map[string]any{
		"title":  "Doctor appointment",
		"starts": "2026-12-16T14:00:00Z",
		"people": []string{mum.ID},
	})
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "calendar", "props": map[string]any{"type": "event", "show": []string{"people"}},
	}), http.StatusCreated)

	page := get(t, h, "/").Body.String()
	if !strings.Contains(page, "Mum") || strings.Contains(page, mum.ID) {
		t.Errorf("the People field should show \"Mum\" not raw ID %q: %.500s", mum.ID, page)
	}
}
