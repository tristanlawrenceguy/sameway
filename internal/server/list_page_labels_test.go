package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// List pages for types with a custom label say the label, not the raw name.
// Acceptance items 1–3 of task 0142: paragraph count, import link, and export
// text all use the type's custom label instead of schema.Plural(t.Name).

func TestListPageCountUsesTheCustomLabel(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Set a custom label on the note type via API.
	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "My Notes",
	})

	// Insert three notes so the list page has records to count.
	for i := 0; i < 3; i++ {
		postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
			"title": "Note " + string(rune('A'+i)),
		})
	}

	body := get(t, h, "/t/note").Body.String()

	// The paragraph under H1 should say "3 My Notes", not "3 notes".
	if !strings.Contains(body, "3 My Notes") {
		t.Errorf("list page count should use the custom label; want \"3 My Notes\" in body, got excerpt: %s", truncate(body))
	}
}

// The Import link on a list page uses the plural custom label.
func TestListPageImportLinkUsesTheCustomLabel(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "My Notes",
	})

	for i := 0; i < 3; i++ {
		postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
			"title": "Note " + string(rune('A'+i)),
		})
	}

	body := get(t, h, "/t/note").Body.String()

	// The Import link renders as >Import<span class="sw-visually-hidden"> Label</span>
	// so we check for the label being used in that pattern.
	if !strings.Contains(body, `>Import<span class="sw-visually-hidden"> My Notes</span>`) {
		t.Errorf("import link should use custom label; want \">Import<span class=\\\"sw-visually-hidden\\\"> My Notes</span>\" in body, got excerpt: %s", truncate(body))
	}
}

// The export section on a list page uses the custom label.
func TestListPageExportTextUsesTheCustomLabel(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "My Notes",
	})

	for i := 0; i < 3; i++ {
		postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
			"title": "Note " + string(rune('A'+i)),
		})
	}

	body := get(t, h, "/t/note").Body.String()

	if !strings.Contains(body, "these 3 My Notes") {
		t.Errorf("export text should use custom label; want \"these 3 My Notes\" in body, got excerpt: %s", truncate(body))
	}
}
