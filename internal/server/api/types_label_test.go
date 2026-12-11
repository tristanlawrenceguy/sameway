package api_test

import (
	"net/http"
	"strings"
	"testing"
)

// TestPostTypeLabelSetsLabel verifies acceptance items 1–2:
// POST /api/types/{name} with a JSON body containing "label" stores it on
// the type. GET /api/describe/types/{name} confirms the label is returned.
func TestPostTypeLabelSetsLabel(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	rec := postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Notes",
	})
	wantStatus(t, rec, http.StatusOK)

	var resp struct {
		Name  string `json:"name"`
		Label string `json:"label"`
	}
	decode(t, rec, &resp)
	if resp.Name != "note" {
		t.Errorf("response name should be %q, got %q", "note", resp.Name)
	}
	if resp.Label != "Notes" {
		t.Errorf("POST label: expected %q, got %q", "Notes", resp.Label)
	}

	// Verify the label persists to describe.
	var desc struct {
		Label string `json:"label"`
	}
	descRec := get(t, h, "/api/describe/types/note")
	wantStatus(t, descRec, http.StatusOK)
	decode(t, descRec, &desc)
	if desc.Label != "Notes" {
		t.Errorf("describe label after POST: expected %q, got %q", "Notes", desc.Label)
	}
}

// POST /api/types/{name} without a label field is a no-op and returns 200.
func TestPostTypeLabelNoBodyIsNoop(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	rec := postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{})
	wantStatus(t, rec, http.StatusOK)

	var resp struct {
		Label string `json:"label"`
	}
	decode(t, rec, &resp)
	if resp.Label != "" {
		t.Errorf("POST with no label should leave it empty, got %q", resp.Label)
	}

	descRec := get(t, h, "/api/describe/types/note")
	var desc struct {
		Label string `json:"label"`
	}
	wantStatus(t, descRec, http.StatusOK)
	decode(t, descRec, &desc)
	if desc.Label != "" {
		t.Errorf("describe label after POST with no body: expected empty, got %q", desc.Label)
	}
}

// PATCH /api/types/{name} with {label: "..."} updates only that field on
// an existing type. GET describe confirms the new value.
func TestPatchTypeLabelUpdatesLabel(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// First set a label via POST so there is one to update.
	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Notes",
	})

	rec := postJSON(t, h, http.MethodPatch, "/api/types/note", map[string]any{
		"label": "Reminders",
	})
	wantStatus(t, rec, http.StatusOK)

	var resp struct {
		Name  string `json:"name"`
		Label string `json:"label"`
	}
	decode(t, rec, &resp)
	if resp.Name != "note" {
		t.Errorf("response name should be %q, got %q", "note", resp.Name)
	}
	if resp.Label != "Reminders" {
		t.Errorf("PATCH label: expected %q, got %q", "Reminders", resp.Label)
	}

	descRec := get(t, h, "/api/describe/types/note")
	var desc struct {
		Label string `json:"label"`
	}
	wantStatus(t, descRec, http.StatusOK)
	decode(t, descRec, &desc)
	if desc.Label != "Reminders" {
		t.Errorf("describe label after PATCH: expected %q, got %q", "Reminders", desc.Label)
	}
}

// PATCH /api/types/{name} on a non-existent type returns 404 with a message.
func TestPatchNonExistentTypeReturns404(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	rec := postJSON(t, h, http.MethodPatch, "/api/types/nonexistent", map[string]any{
		"label": "Something",
	})
	wantStatus(t, rec, http.StatusNotFound)
	body := rec.Body.String()
	if !strings.Contains(body, "nonexistent") {
		t.Errorf("404 body should name the type: %.300s", body)
	}
}

// POST /api/types/{name} with an empty body also returns success and is a no-op.
func TestPostTypeLabelEmptyBody(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	rec := postJSON(t, h, http.MethodPost, "/api/types/note", nil)
	wantStatus(t, rec, http.StatusOK)

	descRec := get(t, h, "/api/describe/types/note")
	var desc struct {
		Label string `json:"label"`
	}
	wantStatus(t, descRec, http.StatusOK)
	decode(t, descRec, &desc)
	if desc.Label != "" {
		t.Errorf("describe label after POST with nil body: expected empty, got %q", desc.Label)
	}
}

// TestPostTypeLabelShowsInNavigationOnRecordPage verifies acceptance item 3:
// after setting a label via POST, records of that type show the custom label
// on their pages — specifically in the sidebar navigation which is rendered
// alongside list and detail pages.
func TestPostTypeLabelShowsInNavigationOnRecordPage(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Set a custom label via POST /api/types/{name}.
	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "My Notes",
	})

	// Create a record so there is something to view on the page.
	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{"title": "A note"}), &rec)

	// GET the list page and verify the custom label appears in navigation.
	page := get(t, h, "/t/note")
	wantStatus(t, page, http.StatusOK)
	body := page.Body.String()

	navStart := strings.Index(body, `aria-label="Main"`)
	if navStart < 0 {
		t.Fatal("page has no Main navigation")
	}
	navEnd := strings.Index(body[navStart:], "</nav>")
	if navEnd < 0 {
		t.Fatal("page navigation has no closing </nav>")
	}
	nav := body[navStart : navStart+navEnd]

	// Verify we extracted the right nav element.
	if !strings.Contains(nav, `aria-label="Main"`) {
		t.Fatal("extracted nav does not contain aria-label=Main")
	}

	if !strings.Contains(nav, "My Notes") {
		t.Errorf("navigation on record page should show custom label 'My Notes'; got:\n%s", truncate(nav))
	}
}
