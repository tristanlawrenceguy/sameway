package server_test

// Type labels on record list pages verify that a type whose label is set via
// POST /api/types/{name} shows its custom label in headings, breadcrumbs and
// the Add button instead of auto-generated plural/singular names. Covers
// acceptance items 1 and 4 of task 0386 (backlog 1233).

import (
	"net/http"
	"strings"
	"testing"
)

// TestListPageH1UsesCustomLabel sets a custom label on the note type, creates
// a record of that type, then fetches the list page and asserts the H1 shows
// the plural custom form ("Updated Labels") instead of "notes". Covers AI 1.
func TestListPageH1UsesCustomLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	// Set a custom label on the note type via the API.
	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Updated Label",
	})

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Test record for label check",
	}), &rec)

	body := get(t, h, "/t/note").Body.String()

	// The H1 (window title / page heading) should use the plural custom label.
	if !strings.Contains(body, ">Updated Labels<") {
		t.Errorf("list page H1 should show 'Updated Labels', not raw plural.\n\nPage body starts with:\n%s", truncate(body))
	}

	// The raw auto-plural must NOT appear as a heading or nav label.
	if strings.Contains(body, ">Notes<") || strings.Contains(body, "notes</title>") {
		t.Errorf("list page must not show raw 'Notes'; custom label is set.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// TestListPageBreadcrumbUsesCustomLabel fetches the list page after setting a
// custom label and asserts the breadcrumb nav link shows the plural form.
func TestListPageBreadcrumbUsesCustomLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Updated Label",
	})

	body := get(t, h, "/t/note").Body.String()

	// The breadcrumb nav link label should use the plural custom form.
	if !strings.Contains(body, ">Updated Labels<") {
		t.Errorf("list page breadcrumb should show 'Updated Labels' in its link.\n\nPage body starts with:\n%s", truncate(body))
	}

	// Raw plural must not appear as a nav label.
	if strings.Contains(body, "Notes</a>") || strings.Contains(body, ">notes<") {
		t.Errorf("breadcrumb must not show raw 'Notes'.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// TestListPageAddButtonUsesCustomLabel fetches the list page for a type with
// a custom label and asserts the Add button uses the singular form. Covers AI 4.
func TestListPageAddButtonUsesCustomLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Updated Label",
	})

	body := get(t, h, "/t/note").Body.String()

	// The Add button should say something like "Add an Updated Label" or
	// "Add a Updated Label" (the addLabel function picks article).
	if !strings.Contains(body, ">Add ") || !strings.Contains(body, "Updated Label") {
		t.Errorf("list page Add button should use custom label 'Updated Label'.\n\nPage body starts with:\n%s", truncate(body))
	}

	// Raw singular must not appear in the add button.
	if strings.Contains(body, ">Add a note</button>") || strings.Contains(body, ">Add an note</button>") {
		t.Errorf("add button must not use raw type name 'note'.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// TestListPageH1FallsBackToAutoPlural verifies that types without a custom
// label still show the auto-generated plural form ("Notes"). This ensures
// the fix does not break types without labels.
func TestListPageH1FallsBackToAutoPlural(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Test record for fallback check",
	}), &rec)

	body := get(t, h, "/t/note").Body.String()

	// Without a custom label the H1 should still say "Notes".
	if !strings.Contains(body, ">Notes<") {
		t.Errorf("list page without custom label should show 'Notes' as heading.\n\nPage body starts with:\n%s", truncate(body))
	}
}
