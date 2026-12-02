package server_test

import (
	"strings"
	"testing"
	"time"
)

// An interaction's kind field is labelled Kind, not Type: its detail page
// shows <dt>Kind</dt><dd>Call</dd>, never <dt>Type</dt>. The "With" person
// label is unaffected. (Acceptance 1 & 3)
func TestInteractionDetailShowsKindNotType(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	p, _ := a.Store.Create("person", map[string]any{"name": "Ana Silva"})

	// A call-type interaction with its kind chosen.
	rec, _ := a.Store.Create("interaction", map[string]any{
		"summary": "Talked about the trip",
		"person":  p.ID,
		"kind":    "call",
		"at":      time.Now().AddDate(0, 0, -1).Format(time.RFC3339),
	})

	page := get(t, h, "/t/interaction/"+rec.ID).Body.String()

	if !strings.Contains(page, `<dt>Kind</dt>`) {
		t.Errorf("interaction detail should show <dt>Kind</dt>\n%s", truncate(page))
	}
	if strings.Contains(page, `<dt>Type</dt>`) {
		t.Errorf("interaction detail must not show <dt>Type</dt>; found in:\n%s", truncate(page))
	}

	// The person label "With" is unaffected.
	if !strings.Contains(page, "<dt>With</dt>") {
		t.Errorf("interaction should still show the With label\n%s", truncate(page))
	}
	if strings.Contains(page, `<bdi>Ana Silva</bdi>`) {
		// Good — "With Ana Silva" renders correctly.
	} else {
		t.Errorf("interaction should contain \"Ana Silva\" in a bdi\n%s", truncate(page))
	}

	// Other record types are unaffected. (Acceptance 3)
	for _, path := range []string{"/t/task", "/t/entry", "/t/project"} {
		pg := get(t, h, path).Body.String()
		if strings.Contains(pg, `<dt>Type</dt>`) || strings.Contains(pg, `<dt>Kind</dt>`) {
			t.Errorf("%s should not show <dt>Type</dt> or <dt>Kind</dt>\n%s", path, truncate(pg))
		}
	}

	// Enum value renders as display name. (Acceptance 2)
	if !strings.Contains(page, "Call") {
		t.Errorf("interaction should display \"Call\" as the kind value\n%s", truncate(page))
	}
}
