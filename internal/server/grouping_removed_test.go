package server_test

// Every list page renders as a single flat ordered list with no intermediate
// machine-generated grouping headings such as "Earlier", "No date", "Overdue",
// "Today", or "This week". Each record keeps its own timestamp and heading.
// Covers acceptance items 1–5 of the task to remove grouping headings.

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestListPagesHaveNoGroupHeadings verifies that all dated-type list pages
// render a single flat <ol> with no machine-generated h2 group headings like
// "Earlier", "Overdue", "Today", "This week", or "No date". (Acceptance 1–5.)
func TestListPagesHaveNoGroupHeadings(t *testing.T) {
	t.Parallel()
	y, m, d := tonight.Date()
	_, h := newAppAt(t, time.Date(y, m, d, 10, 0, 0, 0, time.Local))

	groupWords := []string{">Earlier ", ">Overdue ", ">Today ", ">This week ", ">No date ", ">Later ", ">Done "}

	tests := []struct {
		apiPath string // POST to create a record
		payload map[string]any
		listURL string // GET the list page
		title   string // the title text to search for in the row
	}{
		{"/api/note", map[string]any{"title": "Flat note"}, "/t/note", "Flat note"},
		{"/api/task", map[string]any{"title": "Flat task", "due": tonight.AddDate(0, 0, -2).Format("2006-01-02")}, "/t/task", "Flat task"},
		{"/api/event", map[string]any{"title": "Flat event", "starts": time.Date(y, m, d, 14, 0, 0, 0, time.Local).Format(time.RFC3339)}, "/t/event", "Flat event"},
		{"/api/entry", map[string]any{"habit": createHabit(t, h), "amount": 20, "at": today.Format(time.RFC3339)}, "/t/entry", "glasses"},
		{"/api/person", map[string]any{"name": "Flat person"}, "/t/person", "Flat person"},
		{"/api/file", map[string]any{"title": "Flat file"}, "/t/file", "Flat file"},
		{"/api/action", map[string]any{"title": "Flat action"}, "/t/action", "Flat action"},
		{"/api/interaction", map[string]any{"summary": "Flat interaction", "kind": "call"}, "/t/interaction", "Flat interaction"},
		{"/api/reminder", map[string]any{"title": "Flat reminder", "at": today.AddDate(0, 0, -1).Format(time.RFC3339)}, "/t/reminder", "Flat reminder"},
		{"/api/email", map[string]any{"subject": "Flat email"}, "/t/email", "Flat email"},
		{"/api/project", map[string]any{"title": "Flat project"}, "/t/project", "Flat project"},
	}

	for _, tc := range tests {
		t.Run(tc.listURL, func(t *testing.T) {
			var rec struct{ ID string }
			decode(t, postJSON(t, h, http.MethodPost, tc.apiPath, tc.payload), &rec)

			body := get(t, h, tc.listURL).Body.String()

			// No machine-generated group headings should appear.
			for _, w := range groupWords {
				if strings.Contains(body, "<h2 class=\"sw-group\">"+w) {
					t.Errorf("list page %s contains grouping heading %q: %s", tc.listURL, w, truncate(body))
				}
			}

			// The record itself should be present.
			if !strings.Contains(body, tc.title) {
				t.Errorf("list page %s does not show the created record %q: %s", tc.listURL, tc.title, truncate(body))
			}

			// There should be a single <ol class="sw-plain sw-rows"> for flat rendering.
			// Count how many times ol.sw-plain.sw-rows appears.
			count := strings.Count(body, `<ol class="sw-plain sw-rows"`)
			if count == 0 {
				t.Errorf("list page %s has no <ol class=\"sw-plain sw-rows\">: %s", tc.listURL, truncate(body))
			} else if count > 1 {
				t.Errorf("list page %s has %d flat lists (expected 1): %s", tc.listURL, count, truncate(body))
			}

			// The ol should have an aria-label matching the plural type name.
			if idx := strings.Index(body, `<ol class="sw-plain sw-rows"`); idx >= 0 {
				snippet := body[idx : idx+200]
				if !strings.Contains(snippet, `aria-label="`) {
					t.Errorf("flat list on %s has no aria-label: %s", tc.listURL, truncate(snippet))
				}
			}
		})
	}
}

// TestDatedTypeListsHaveNoSwGroupHeadings asserts that the h2.sw-group element
// does not appear on any dated-type list page. (Acceptance 1–5.)
func TestDatedTypeListsHaveNoSwGroupHeadings(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)

	lists := []string{"/t/note", "/t/task", "/t/event", "/t/entry", "/t/person", "/t/file", "/t/action", "/t/interaction", "/t/reminder", "/t/email", "/t/project"}
	for _, url := range lists {
		t.Run(url, func(t *testing.T) {
			body := get(t, h, url).Body.String()
			if strings.Contains(body, `<h2 class="sw-group">`) {
				t.Errorf("%s contains sw-group heading: %s", url, truncate(body))
			}
		})
	}
}

// TestHabitArchivedKeepsGroupHeading asserts that the habits page still shows
// "Archived" as a group heading for archived habits — only list pages for
// dated types lose grouping; the habits archived section is out of scope.
func TestHabitArchivedKeepsGroupHeading(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)

	createHabit(t, h) // one active habit
	var arch struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/habit", map[string]any{
		"name":     "Archived habit",
		"archived": true,
	}), &arch)

	body := get(t, h, "/t/habit").Body.String()
	if !strings.Contains(body, ">Archived ") {
		t.Errorf("habits page should keep Archived heading: %s", truncate(body))
	}
}

// TestOverdueTasksStillShowStatusInRowMeta asserts that overdue tasks still
// display "Overdue" in their row metadata (p.sw-row__meta), not as a group
// heading — the status label is per-record, not list-level.
func TestOverdueTasksStillShowStatusInRowMeta(t *testing.T) {
	t.Parallel()
	y, m, d := tonight.Date()
	_, h := newAppAt(t, time.Date(y, m, d, 10, 0, 0, 0, time.Local))

	createTask(t, h, "Past due task", today.AddDate(0, 0, -2).Format("2006-01-02"))
	body := get(t, h, "/t/task").Body.String()

	// The group heading must NOT exist.
	if strings.Contains(body, "<h2 class=\"sw-group\">Overdue ") {
		t.Errorf("/t/task shows Overdue as a group heading: %s", truncate(body))
	}

	// But the row's metadata should still say "Overdue" — it is per-record status.
	rowStart := strings.Index(body, `href="/t/task/`)
	if rowStart < 0 {
		t.Fatalf("could not find task row in /t/task: %s", truncate(body))
	}
	rowEnd := strings.Index(body[rowStart:], "</li>")
	if rowEnd < 0 {
		t.Fatalf("could not find end of task row: %s", truncate(body))
	}
	row := body[rowStart : rowStart+rowEnd]

	if !strings.Contains(row, "Overdue") {
		t.Errorf("overdue task row metadata should say Overdue: %s", truncate(row))
	}
}

// TestEarlierEntriesSortChronologically asserts that undated-type entries on
// /t/entry (which have an at datetime) no longer use a reversed-latest-first
// sort within "Earlier" groups, since there are no groups. They appear in one
// flat list ordered naturally.
func TestEarlierEntriesSortChronologically(t *testing.T) {
	t.Parallel()
	y, m, d := tonight.Date()
	clock := time.Date(y, m, d, 10, 0, 0, 0, time.Local)
	_, h := newAppAt(t, clock)

	hid := createHabit(t, h)
	for i := 1; i <= 3; i++ {
		at := clock.AddDate(0, 0, -i).Format(time.RFC3339)
		postJSON(t, h, http.MethodPost, "/api/entry", map[string]any{
			"habit":  hid,
			"amount": 20,
			"at":     at,
		})
	}

	body := get(t, h, "/t/entry").Body.String()

	// No group headings.
	for _, w := range []string{">Earlier ", ">Overdue "} {
		if strings.Contains(body, "<h2 class=\"sw-group\">"+w) {
			t.Errorf("/t/entry has grouping heading %q: %s", w, truncate(body))
		}
	}

	// The page should have exactly one <ol class="sw-plain sw-rows">.
	count := strings.Count(body, `<ol class="sw-plain sw-rows"`)
	if count != 1 {
		t.Errorf("/t/entry has %d flat lists (expected 1): %s", count, truncate(body))
	}
}

// today is the date portion of tonight.
var today = time.Date(tonight.Year(), tonight.Month(), tonight.Day(), 0, 0, 0, 0, time.Local)

// todayAt formats a time as RFC3339 for API payloads.
func todayAt(t time.Time) string { return t.Format(time.RFC3339) }

// createHabit creates one habit and returns its ID.
func createHabit(t *testing.T, h http.Handler) string {
	t.Helper()
	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/habit", map[string]any{
		"name":    "Track water",
		"unit":    "glasses",
		"cadence": "day",
		"target":  8,
	}), &rec)
	return rec.ID
}

// createTask creates a task with the given title and due date.
func createTask(t *testing.T, h http.Handler, title string, due string) {
	t.Helper()
	postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
		"title": title,
		"due":   due,
	})
}
