package server_test

// Note and action list rows show an "Added" label before their timestamp,
// matching how Person and File rows work. Without it screen readers hear only
// the bare relative date ("today at 2:08pm") with zero context. Acceptance
// item 1 of task 0349 (backlog 1051).

import (
	"net/http"
	"strings"
	"testing"
)

// TestNoteListRowShowsCreatedLabel verifies that a note row on /t/note shows an
// "Created" label before its time element, so screen readers announce "Created
// today at …am/pm" instead of a bare relative date. (Acceptance 1 of task 0377.)
func TestNoteListRowShowsCreatedLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Test note for created label",
	}), &rec)

	body := get(t, h, "/t/note").Body.String()

	rowStart := strings.Index(body, `href="/t/note/`+rec.ID)
	if rowStart < 0 {
		t.Fatalf("could not find note row in page\n%s", truncate(body))
	}
	rowEnd := strings.Index(body[rowStart:], "</li>")
	if rowEnd < 0 {
		t.Fatalf("could not find end of note row\n%s", truncate(body))
	}
	row := body[rowStart : rowStart+rowEnd]

	// The row must contain "Created" immediately before a time element.
	if !strings.Contains(row, "Created <time") && !strings.Contains(row, "Created<time") {
		t.Errorf("note list row should show an 'Created' label before the date.\nRow HTML: %s", truncate(row))
	}

	// The time element must still be present (the date is not removed).
	if !strings.Contains(row, "<time ") {
		t.Errorf("note list row should still contain a <time> element with the date.\nRow HTML: %s", truncate(row))
	}
}

// TestActionListRowShowsAddedLabel verifies that an action row on /t/action
// shows an "Added" label before its time element, matching how Person and File
// rows work. (Acceptance 1.)
func TestActionListRowShowsAddedLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/action", map[string]any{
		"title": "Test action for added label",
	}), &rec)

	body := get(t, h, "/t/action").Body.String()

	rowStart := strings.Index(body, `href="/t/action/`+rec.ID)
	if rowStart < 0 {
		t.Fatalf("could not find action row in page\n%s", truncate(body))
	}
	rowEnd := strings.Index(body[rowStart:], "</li>")
	if rowEnd < 0 {
		t.Fatalf("could not find end of action row\n%s", truncate(body))
	}
	row := body[rowStart : rowStart+rowEnd]

	// The row must contain "Added" immediately before a time element.
	if !strings.Contains(row, "Added <time") && !strings.Contains(row, "Added<time") {
		t.Errorf("action list row should show an 'Added' label before the date.\nRow HTML: %s", truncate(row))
	}

	// The time element must still be present (the date is not removed).
	if !strings.Contains(row, "<time ") {
		t.Errorf("action list row should still contain a <time> element with the date.\nRow HTML: %s", truncate(row))
	}
}
