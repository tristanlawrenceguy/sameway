package server_test

// List pages must not show machine-generated grouping headings like
// "Earlier", "No date", "Overdue", "Today", or "This week" between items.
// Each item should flow as part of a single flat list with its own timestamp,
// letting readers determine recency without artificial category labels.

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// groupWords is the set of machine-generated grouping headings to check for.
var groupWords = []string{">Earlier ", ">No date ", ">Overdue ", ">Today ", ">This week "}

// TestNoGroupHeadingsOnEventList verifies that /t/event does not contain
// an "Earlier" grouping heading between events. Each event has its own h2
// with a timestamp instead of being grouped under "Earlier N events".
// (Acceptance 1.)
func TestNoGroupHeadingsOnEventList(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	now := tonight
	for i := 1; i <= 3; i++ {
		a.Store.Create("event", map[string]any{
			"title":  fmt.Sprintf("Event %d", i),
			"starts": now.AddDate(0, 0, -i).Format(time.RFC3339),
		})
	}

	body := get(t, h, "/t/event").Body.String()
	for _, word := range groupWords {
		if strings.Contains(body, word) {
			t.Errorf("/t/event must not contain a '%s' grouping heading; found in:\n%s", word[:len(word)-1], truncate(body))
		}
	}
}

// TestNoGroupHeadingsOnTaskList verifies that /t/task does not contain
// "This week", "Overdue" or any other machine-generated grouping headings.
// (Acceptance 5.)
func TestNoGroupHeadingsOnTaskList(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	now := tonight
	// Create overdue and future tasks so there are items to group.
	for i := 1; i <= 3; i++ {
		a.Store.Create("task", map[string]any{
			"title": fmt.Sprintf("Task %d", i),
			"due":   now.AddDate(0, 0, -i).Format("2006-01-02"),
		})
	}
	a.Store.Create("task", map[string]any{
		"title": "Future task",
		"due":   now.AddDate(0, 0, 3).Format("2006-01-02"),
	})

	body := get(t, h, "/t/task").Body.String()
	for _, word := range groupWords {
		if strings.Contains(body, word) {
			t.Errorf("/t/task must not contain a '%s' grouping heading; found in:\n%s", word[:len(word)-1], truncate(body))
		}
	}
}

// TestNoGroupHeadingsOnInteractionList verifies that /t/interaction does
// not contain "Earlier" or "No date" grouping headings.
// (Acceptance 2.)
func TestNoGroupHeadingsOnInteractionList(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	now := tonight
	for i := 1; i <= 3; i++ {
		a.Store.Create("interaction", map[string]any{
			"summary": fmt.Sprintf("Call with %s", []string{"Ana", "Ben", "Cara"}[i-1]),
			"at":      now.AddDate(0, 0, -i).Format(time.RFC3339),
		})
	}

	body := get(t, h, "/t/interaction").Body.String()
	for _, word := range groupWords {
		if strings.Contains(body, word) {
			t.Errorf("/t/interaction must not contain a '%s' grouping heading; found in:\n%s", word[:len(word)-1], truncate(body))
		}
	}
}

// TestNoGroupHeadingsOnReminderList verifies that /t/reminder does not
// contain machine-generated grouping headings. (Acceptance 6.)
func TestNoGroupHeadingsOnReminderList(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	now := tonight
	for i := 1; i <= 3; i++ {
		a.Store.Create("reminder", map[string]any{
			"title": fmt.Sprintf("Reminder %d", i),
			"at":    now.Add(time.Duration(i) * time.Hour).Format(time.RFC3339),
		})
	}

	body := get(t, h, "/t/reminder").Body.String()
	for _, word := range groupWords {
		if strings.Contains(body, word) {
			t.Errorf("/t/reminder must not contain a '%s' grouping heading; found in:\n%s", word[:len(word)-1], truncate(body))
		}
	}
}

// TestNoGroupHeadingsOnNoteActionPersonProjectLists verifies that /t/note,
// /t/action, /t/person and /t/project do not contain machine-generated
// grouping headings. (Acceptances 4, 6.)
func TestNoGroupHeadingsOnNoteActionPersonProjectLists(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	for _, tc := range []struct {
		typ   string
		title string
	}{
		{"note", "A note"},
		{"action", "An action item"},
		{"person", "Alice Smith"},
		{"project", "A project"},
	} {
		a.Store.Create(tc.typ, map[string]any{"title": tc.title})
	}

	for _, path := range []string{"/t/note", "/t/action", "/t/person", "/t/project"} {
		body := get(t, h, path).Body.String()
		for _, word := range groupWords {
			if strings.Contains(body, word) {
				t.Errorf("%s must not contain a '%s' grouping heading; found in:\n%s", path, word[:len(word)-1], truncate(body))
			}
		}
	}
}

// TestHabitListArchivedHeadingStays verifies that the "Archived" status-based
// heading on /t/habit remains — this is about done/archived state, not a
// machine-generated date grouping like "Earlier". (Out of scope per plan.)
func TestHabitListArchivedHeadingStays(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	// Create an archived habit.
	a.Store.Create("habit", map[string]any{"name": "Old one", "archived": true})

	body := get(t, h, "/t/habit").Body.String()
	if !strings.Contains(body, ">Archived ") {
		t.Errorf("/t/habit should still show 'Archived' for done habits; found in:\n%s", truncate(body))
	}
}
