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

// TestListPageAddButtonFallsBackToSingularRawName verifies that when a type
// has no custom label the Add button uses the singular form of the raw type
// name (e.g. "note") rather than the plural ("notes"). Covers AI 2.
func TestListPageAddButtonFallsBackToSingularRawName(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	body := get(t, h, "/t/note").Body.String()

	// The Add button should say "Add a note" (singular raw name), not
	// "Add a notes" or any plural form.
	if !strings.Contains(body, ">Add a note") {
		t.Errorf("add button for type without custom label should use singular raw name 'note'.\n\nPage body starts with:\n%s", truncate(body))
	}

	// Must not show the plural in the add button.
	if strings.Contains(body, ">Add a notes</button>") || strings.Contains(body, ">Add an notes</button>") {
		t.Errorf("add button must not use plural raw name 'notes'.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// TestListPageAddButtonHasVisuallyHiddenContext verifies that the Add button
// on a list page includes a visually-hidden context span with the lowercase
// type name, so screen readers hear both the custom label and the raw type.
// Covers AI 3.
func TestListPageAddButtonHasVisuallyHiddenContext(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	// Set a custom label on the note type via the API.
	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Updated Label",
	})

	body := get(t, h, "/t/note").Body.String()

	// The Add button should contain a visually-hidden context span with the
	// lowercase type name ("note"), matching how list group headings and other
	// surfaces present type identification for screen readers.
	if !strings.Contains(body, `class="sw-visually-hidden"> note</span>`) {
		t.Errorf("add button must include a visually-hidden context span with the lowercase type name.\n\nPage body starts with:\n%s", truncate(body))
	}

	// The visible label and the context should be in the same button element.
	addBtn := `<button`
	idx := strings.Index(body, addBtn)
	if idx < 0 {
		t.Fatal("could not find Add button")
	}
	rest := body[idx:]
	btnEnd := strings.Index(rest, "</button>")
	if btnEnd < 0 {
		t.Fatal("could not find end of Add button")
	}
	btnContent := rest[:btnEnd]

	// The button should contain both the custom label text and the context span.
	if !strings.Contains(btnContent, "Updated Label") {
		t.Errorf("add button visible text must include custom label 'Updated Label'.\n\nButton content: %s", btnContent)
	}
	if !strings.Contains(btnContent, `class="sw-visually-hidden"> note</span>`) {
		t.Errorf("add button must include visually-hidden context 'note' for screen readers.\n\nButton content: %s", btnContent)
	}
}

// TestListPageAddButtonHasVisuallyHiddenContextNoCustomLabel verifies that the
// Add button on a list page for a type without a custom label also includes a
// visually-hidden context span with the lowercase type name. Covers AI 3.
func TestListPageAddButtonHasVisuallyHiddenContextNoCustomLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	body := get(t, h, "/t/note").Body.String()

	// Even without a custom label the Add button should include a visually-hidden
	// context span with the lowercase type name.
	if !strings.Contains(body, `class="sw-visually-hidden"> note</span>`) {
		t.Errorf("add button for type without custom label must still include a visually-hidden context span.\n\nPage body starts with:\n%s", truncate(body))
	}

	// The visible label and the context should be in the same button element.
	addBtn := `<button`
	idx := strings.Index(body, addBtn)
	if idx < 0 {
		t.Fatal("could not find Add button")
	}
	rest := body[idx:]
	btnEnd := strings.Index(rest, "</button>")
	if btnEnd < 0 {
		t.Fatal("could not find end of Add button")
	}
	btnContent := rest[:btnEnd]

	// The button should contain both the visible label and the context span.
	if !strings.Contains(btnContent, "Add a note") {
		t.Errorf("add button visible text must include 'Add a note'.\n\nButton content: %s", btnContent)
	}
	if !strings.Contains(btnContent, `class="sw-visually-hidden"> note</span>`) {
		t.Errorf("add button must include visually-hidden context 'note' for screen readers.\n\nButton content: %s", btnContent)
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
