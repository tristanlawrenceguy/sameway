package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// TestTaskDetailShowsEventLabelNotCameUpAt asserts that on /t/task/<id>, the
// field linking to the originating event uses the plain word "Event" as its
// <dt> label, not the machine-language term "Came up at".  This covers the
// acceptance item: opening /t/task/<id> shows <dt>Event</dt> instead of
// <dt>Came up at</dt> for the event link field.
func TestTaskDetailShowsEventLabelNotCameUpAt(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Seed an event and a task linked to it through the API (the way a
	// person or assistant really does it).
	var evt struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/event", map[string]any{
		"title":  "Sprint planning",
		"starts": "2026-10-05 14:00",
	}), &evt)

	var taskRec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
		"title": "Follow up from meeting",
		"event": evt.ID,
	}), &taskRec)

	// Load the task detail page and assert on its rendered text.
	body := get(t, h, "/t/task/"+taskRec.ID).Body.String()

	if strings.Contains(body, "<dt>Came up at</dt>") {
		t.Error("task detail should show <dt>Event</dt>, not <dt>Came up at</dt>")
	}
	if !strings.Contains(body, "<dt>Event</dt>") {
		t.Error("task detail is missing <dt>Event</dt> for the event link field")
	}
}
