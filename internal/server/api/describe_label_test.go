package api_test

import (
	"net/http"
	"strings"
	"testing"
)

// GET /api/describe/types/{name} returns the type's label so an agent can read
// a human-readable name. Types without a custom label return "" — no errors.
func TestDescribeTypeIncludesLabel(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var note struct {
		Name        string
		Label       string `json:"label"`
		Description string
	}
	rec := get(t, h, "/api/describe/types/note")
	wantStatus(t, rec, http.StatusOK)
	decode(t, rec, &note)
	if note.Name != "note" {
		t.Errorf("name should be %q, got %q", "note", note.Name)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"label"`) {
		t.Errorf("the response must include a \"label\" key: %.500s", body)
	}
	if note.Label != "" {
		t.Errorf("a type with no custom label should be empty string, got %q", note.Label)
	}
}

// The types list also includes the label field on each entry.
func TestDescribeTypesListIncludesLabel(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var types []struct {
		Name  string `json:"name"`
		Label string `json:"label"`
	}
	rec := get(t, h, "/api/describe/types")
	wantStatus(t, rec, http.StatusOK)
	decode(t, rec, &types)
	if len(types) == 0 {
		t.Fatal("the types part should list the content types")
	}
	for _, tp := range types {
		body := get(t, h, "/api/describe/types/"+tp.Name).Body.String()
		if !strings.Contains(body, `"label"`) {
			t.Errorf("GET /api/describe/types/%s should include a \"label\" key: %.500s", tp.Name, body)
		}
	}
}
