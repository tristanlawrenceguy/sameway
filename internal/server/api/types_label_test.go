package api_test

import (
	"net/http"
	"strings"
	"testing"
)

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
