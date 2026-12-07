package server_test

// Type labels on record detail pages verify that a type whose label is set via
// POST /api/types/{name} shows its custom label in breadcrumbs, delete button,
// and download links instead of auto-generated singular names. Covers acceptance
// item 3 of task 0386 (backlog 1233).

import (
	"net/http"
	"strings"
	"testing"
)

// TestDetailPageBreadcrumbUsesCustomLabel creates a record whose type has a
// custom label, opens its detail page, and asserts the breadcrumb uses the
// singular form ("Updated Label"), not "note". Covers AI 3 (breadcrumb).
func TestDetailPageBreadcrumbUsesCustomLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Updated Label",
	})

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Test record for breadcrumb check",
	}), &rec)

	body := get(t, h, "/t/note/"+rec.ID).Body.String()

	// The breadcrumb should use the singular custom label.
	if !strings.Contains(body, ">Updated Label<") {
		t.Errorf("detail page breadcrumb should show 'Updated Label' in its link.\n\nPage body starts with:\n%s", truncate(body))
	}

	// Raw singular must not appear as a nav label.
	if strings.Contains(body, "note</a>") || strings.Contains(body, ">note<") {
		t.Errorf("detail page breadcrumb must not show raw 'note'.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// TestDetailPageDeleteButtonUsesCustomLabel fetches the detail page for a record
// whose type has a custom label and asserts the delete button uses that label.
func TestDetailPageDeleteButtonUsesCustomLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Updated Label",
	})

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Test record for delete check",
	}), &rec)

	body := get(t, h, "/t/note/"+rec.ID).Body.String()

	// The delete button should say something like "Delete Updated Label".
	if !strings.Contains(body, ">Delete ") || !strings.Contains(body, "Updated Label") {
		t.Errorf("detail page delete button should use custom label 'Updated Label'.\n\nPage body starts with:\n%s", truncate(body))
	}

	// Raw singular must not appear in the delete button.
	if strings.Contains(body, ">Delete a note</button>") || strings.Contains(body, "Delete an note") {
		t.Errorf("delete button must not use raw type name 'note'.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// TestDetailPageDownloadLinkUsesCustomLabel fetches the detail page and asserts
// the export/download link text uses the singular custom label.
func TestDetailPageDownloadLinkUsesCustomLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Updated Label",
	})

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Test record for download check",
	}), &rec)

	body := get(t, h, "/t/note/"+rec.ID).Body.String()

	// The export component's "what" should say something like "this Updated Label".
	if !strings.Contains(body, " this Updated Label") {
		t.Errorf("detail page download link text should use custom label 'Updated Label'.\n\nPage body starts with:\n%s", truncate(body))
	}

	// Raw singular must not appear in the export text.
	if strings.Contains(body, ">this note<") || strings.Contains(body, " this note</a>") {
		t.Errorf("download link must not use raw type name 'note'.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// TestDetailAddButtonFallsBackToAutoSingular verifies that a type without
// a custom label still shows auto-generated text in the Add button.
func TestDetailAddButtonFallsBackToAutoSingular(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	body := get(t, h, "/t/note").Body.String()

	// Without a custom label the add button should say "Add a note".
	if !strings.Contains(body, ">Add a note</button>") && !strings.Contains(body, ">Add an note</button>") {
		t.Errorf("list page without custom label should show 'Add a note' or similar.\n\nPage body starts with:\n%s", truncate(body))
	}
}
