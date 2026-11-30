package server_test

// List pages must not show machine-generated date-group headings such as
// "Earlier", "No date", "Overdue", "Today", or "This week" between the page
// heading and the list entries. Items flow in a single ordered list without
// intermediate section headers. (Backlog 1085.)

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestEventListHasNoEarlierHeading(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)
	now := tonight
	for i := 1; i <= 3; i++ {
		a.Store.Create("event", map[string]any{
			"title":  "Old event " + string(rune('0'+i)),
			"starts": now.AddDate(0, 0, -10-i).Format(time.RFC3339),
		})
	}

	body := get(t, h, "/t/event").Body.String()
	if strings.Contains(body, ">Earlier ") {
		t.Errorf("/t/event should not contain an 'Earlier' group heading; body contains: %s", truncate(body))
	}
	_ = a // used above to create events
}

func TestInteractionListHasNoEarlierOrNoDateHeading(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)
	now := tonight
	for i := 1; i <= 3; i++ {
		a.Store.Create("interaction", map[string]any{
			"summary": "Old interaction " + string(rune('0'+i)),
			"at":      now.AddDate(0, 0, -20-i).Format(time.RFC3339),
		})
	}
	a.Store.Create("interaction", map[string]any{
		"summary": "No date interaction",
	})

	body := get(t, h, "/t/interaction").Body.String()
	if strings.Contains(body, ">Earlier ") {
		t.Errorf("/t/interaction should not contain an 'Earlier' group heading; body contains: %s", truncate(body))
	}
	// Check for the No date group heading specifically, not record titles that happen to contain "No date".
	if strings.Contains(body, `class="sw-group">No date `) {
		t.Errorf("/t/interaction should not contain a 'No date' group heading; body contains: %s", truncate(body))
	}
}

func TestFileListHasNoNoDateHeading(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	for i := 1; i <= 3; i++ {
		a.Store.Create("file", map[string]any{
			"title": "Unfiled " + string(rune('0'+i)),
		})
	}

	body := get(t, h, "/t/file").Body.String()
	if strings.Contains(body, ">No date ") {
		t.Errorf("/t/file should not contain a 'No date' group heading; body contains: %s", truncate(body))
	}
	_ = a // used above to create files
}

func TestProjectListHasNoNoDateHeading(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	for i := 1; i <= 3; i++ {
		a.Store.Create("project", map[string]any{
			"title": "Old project " + string(rune('0'+i)),
		})
	}

	body := get(t, h, "/t/project").Body.String()
	if strings.Contains(body, ">No date ") {
		t.Errorf("/t/project should not contain a 'No date' group heading; body contains: %s", truncate(body))
	}
	_ = a // used above to create projects
}

func TestTaskListHasNoNoDateHeading(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)
	now := tonight
	for i := 1; i <= 3; i++ {
		a.Store.Create("task", map[string]any{
			"title": "Old task " + string(rune('0'+i)),
		})
	}

	body := get(t, h, "/t/task").Body.String()
	if strings.Contains(body, ">No date ") {
		t.Errorf("/t/task should not contain a 'No date' group heading; body contains: %s", truncate(body))
	}
	_ = now // used above to create tasks
}

func TestNoteListHasNoGroupHeadings(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	for i := 1; i <= 3; i++ {
		a.Store.Create("note", map[string]any{
			"title": "Note " + string(rune('0'+i)),
		})
	}

	body := get(t, h, "/t/note").Body.String()
	for _, heading := range []string{">Earlier ", ">No date ", ">Overdue ", ">Today ", ">This week "} {
		if strings.Contains(body, heading) {
			t.Errorf("/t/note should not contain a '%s' group heading; body contains: %s", heading, truncate(body))
		}
	}
	_ = a // used above to create notes
}

func TestActionListHasNoGroupHeadings(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	for i := 1; i <= 3; i++ {
		a.Store.Create("action", map[string]any{
			"title": "Action " + string(rune('0'+i)),
		})
	}

	body := get(t, h, "/t/action").Body.String()
	for _, heading := range []string{">Earlier ", ">No date ", ">Overdue ", ">Today ", ">This week "} {
		if strings.Contains(body, heading) {
			t.Errorf("/t/action should not contain a '%s' group heading; body contains: %s", heading, truncate(body))
		}
	}
	_ = a // used above to create actions
}

func TestPersonListHasNoGroupHeadings(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	for i := 1; i <= 3; i++ {
		a.Store.Create("person", map[string]any{
			"name": "Person " + string(rune('0'+i)),
		})
	}

	body := get(t, h, "/t/person").Body.String()
	for _, heading := range []string{">Earlier ", ">No date ", ">Overdue ", ">Today ", ">This week "} {
		if strings.Contains(body, heading) {
			t.Errorf("/t/person should not contain a '%s' group heading; body contains: %s", heading, truncate(body))
		}
	}
	_ = a // used above to create persons
}

func TestListEntriesStillPresentAfterRemovingHeadings(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)
	now := tonight

	// Create tasks spanning multiple date groups.
	for i := 1; i <= 3; i++ {
		a.Store.Create("task", map[string]any{
			"title": "Today task",
			"due":   now.Format("2006-01-02"),
		})
	}
	for i := 1; i <= 3; i++ {
		a.Store.Create("task", map[string]any{
			"title": "Future task",
			"due":   now.AddDate(0, 0, 2+i).Format("2006-01-02"),
		})
	}

	body := get(t, h, "/t/task").Body.String()

	// Verify entries are still rendered (check for the ol with sw-rows class).
	if !strings.Contains(body, `class="sw-plain sw-rows"`) {
		t.Errorf("/t/task should still contain a list of rows; body: %s", truncate(body))
	}

	// All task titles should appear.
	for i := 1; i <= 3; i++ {
		if !strings.Contains(body, "Today task") {
			t.Errorf("/t/task should contain 'Today task' entries")
		}
		if !strings.Contains(body, "Future task") {
			t.Errorf("/t/task should contain 'Future task' entries")
		}
	}
	_ = a // used above to create tasks
}

func TestListPageReturnsOk(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	for _, path := range []string{"/t/event", "/t/interaction", "/t/file", "/t/project", "/t/task", "/t/note", "/t/action", "/t/person"} {
		rec := get(t, h, path)
		if rec.Code != http.StatusOK {
			t.Errorf("%s returned %d, want 200: %s", path, rec.Code, truncate(rec.Body.String()))
		}
	}
}
