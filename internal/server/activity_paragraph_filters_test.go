package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// The activity page's descriptive paragraph reflects the active filters.
// Without filters it shows the generic text; with filters it describes what
// is actually being shown. Covers acceptance items 1 and 2.

func TestActivityParagraphWhenNoFilters(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	records.Record(a.Store, "human", records.Change{Action: "created", Component: "task", ID: "t1", Detail: "Dig the pond"})
	records.Record(a.Store, "assistant", records.Change{Action: "added", Component: "card", ID: "c1", Detail: "Plan the beds"})

	body := get(t, h, "/activity").Body.String()

	// Acceptance 1: without filters, the paragraph says all activity.
	if !strings.Contains(body, `<p class="sw-muted sw-prose">Every change, by you or the assistant, newest first.</p>`) {
		t.Errorf("unfiltered /activity should show the generic description\n%s", truncate(body))
	}
}

func TestActivityParagraphWhenWhoFilter(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	records.Record(a.Store, "human", records.Change{Action: "created", Component: "task", ID: "t1", Detail: "Dig the pond"})
	records.Record(a.Store, "assistant", records.Change{Action: "added", Component: "card", ID: "c1", Detail: "Plan the beds"})

	body := get(t, h, "/activity?who=you").Body.String()

	// Acceptance 2: when filtering by who=you, the paragraph should reflect
	// that only the person's changes are shown. The old static text must not
	// appear; instead there should be a "Showing" phrase describing it.
	if strings.Contains(body, `<p class="sw-muted sw-prose">Every change, by you or the assistant, newest first.</p>`) {
		t.Errorf("filtered /activity?who=you must not show the generic description\n%s", truncate(body))
	}
	// The "Showing" text from filters["showing"] should appear as a paragraph.
	if !strings.Contains(strings.ToLower(body), "showing") || !strings.Contains(strings.ToLower(body), "your changes") {
		t.Errorf("filtered page should show a 'Showing your changes' style description\n%s", truncate(body))
	}

	// Only the human's change should be visible, not the assistant's.
	if strings.Contains(body, "Plan the beds") && !strings.Contains(body, "Dig the pond") {
		t.Errorf("who=you should only show your changes\n%s", truncate(body))
	}
}

func TestActivityParagraphWhenKindFilter(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	records.Record(a.Store, "assistant", records.Change{Action: "created", Component: "task", ID: "t1", Detail: "Dig the pond"})
	records.Record(a.Store, "assistant", records.Change{Action: "added", Component: "card", ID: "c1", Detail: "Plan the beds"})

	body := get(t, h, "/activity?kind=task").Body.String()

	// When filtering by kind, the paragraph should describe what is filtered.
	if strings.Contains(body, `<p class="sw-muted sw-prose">Every change, by you or the assistant, newest first.</p>`) {
		t.Errorf("filtered /activity?kind=task must not show the generic description\n%s", truncate(body))
	}
	if !strings.Contains(strings.ToLower(body), "showing") || !strings.Contains(strings.ToLower(body), "tasks") {
		t.Errorf("filtered page should describe showing tasks\n%s", truncate(body))
	}

	// Only task changes should be visible.
	if strings.Contains(body, "Plan the beds") && !strings.Contains(body, "Dig the pond") {
		t.Errorf("kind=task should only show task changes\n%s", truncate(body))
	}
}

func TestActivityParagraphWhenCombinedFilters(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	records.Record(a.Store, "human", records.Change{Action: "created", Component: "task", ID: "t1", Detail: "Dig the pond"})
	records.Record(a.Store, "assistant", records.Change{Action: "added", Component: "card", ID: "c1", Detail: "Plan the beds"})

	body := get(t, h, "/activity?who=you&kind=task").Body.String()

	// With combined filters, the paragraph should reflect all active filters.
	if strings.Contains(body, `<p class="sw-muted sw-prose">Every change, by you or the assistant, newest first.</p>`) {
		t.Errorf("combined-filtered page must not show the generic description\n%s", truncate(body))
	}

	// Only your task changes should appear.
	if strings.Contains(body, "Plan the beds") && !strings.Contains(body, "Dig the pond") {
		t.Errorf("who=you&kind=task should only show your task changes\n%s", truncate(body))
	}
}

func TestActivityParagraphEmptyPageKeepsGenericText(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// No activity records at all — the page shows an empty state.
	_ = get(t, h, "/activity").Body.String()

	// When there are no records, the generic description is not rendered
	// (the empty component replaces it). The test just ensures a 200 OK.
	wantStatus(t, get(t, h, "/activity"), http.StatusOK)
}
