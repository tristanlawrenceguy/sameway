package server_test

import (
	"strings"
	"testing"
)

// Duplicate-titled tasks without a due date are told apart by ordinal labels
// ("first of N", "second of N") on their list row links, never by raw timestamps
// like "(added Yesterday at 12:40pm)" — backlog item 1119. Acceptance #1 and #3.
func TestUndatedDuplicateTasksShowOrdinalNotTimestampInRowLinks(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)

	// Create three tasks with the same title and no due date.
	for range 3 {
		wantStatus(t, postJSON(t, h, "POST", "/api/task", map[string]any{
			"title": "Call plumber",
		}), 201)
	}

	list := get(t, h, "/t/task").Body.String()

	// Collect the visible text of task links.
	var titles []string
	for _, n := range names(t, list, "link") {
		if strings.HasPrefix(n, "Call plumber") {
			titles = append(titles, n)
		}
	}

	if len(titles) != 3 {
		t.Fatalf("expected three task links with title 'Call plumber', got %d: %q", len(titles), titles)
	}

	// At least one link must be bare (just the title, no suffix). Acceptance #3.
	hasBare := false
	for _, tc := range titles {
		if tc == "Call plumber" {
			hasBare = true
			break
		}
	}
	if !hasBare {
		t.Errorf("at least one duplicate task link should be bare (just 'Call plumber') per acceptance #3; got all with suffixes: %q", titles)
	}

	// Every duplicated task must carry a context string " of 3)". Acceptance #1.
	for _, tc := range titles {
		if tc == "Call plumber" {
			continue // bare is fine for the first one
		}
		if !strings.Contains(tc, " of 3)") {
			t.Errorf("duplicate task link text %q should contain ' of 3)' (ordinal label like 'second of 3'); got raw timestamp or other suffix", tc)
		}
		if strings.Contains(tc, "(added ") {
			t.Errorf("duplicate task link %s contains raw timestamp disambiguation '(added …)'; should use ordinal labels per acceptance #1", tc)
		}
		if strings.HasPrefix(tc, "Call plumber (id ") {
			t.Errorf("task link %q shows an id as apart text; duplicate tasks should use ordinal labels", tc)
		}
	}

	// No "(added ..." anywhere on the listing page in user-facing text.
	if strings.Contains(list, "(added ") {
		t.Fatalf("the task listing contains raw timestamp disambiguation '(added …)'; duplicate tasks should use ordinal labels like 'first of 3', not machine timestamps")
	}
}

// Unique-titled tasks show no apart text at all on their list row links.
// Acceptance #2: "Tasks that are not duplicates (unique titles) do not show
// any ordinal or timestamp disambiguation suffix in their list row links."
func TestUniqueTaskTitleHasNoApartSuffix(t *testing.T) {
	t.Parallel()
	_, h := newAppAt(t, tonight)

	wantStatus(t, postJSON(t, h, "POST", "/api/task", map[string]any{
		"title": "Single unique task",
	}), 201)

	list := get(t, h, "/t/task").Body.String()

	var titles []string
	for _, n := range names(t, list, "link") {
		if strings.HasPrefix(n, "Single unique task") {
			titles = append(titles, n)
		}
	}

	if len(titles) == 0 {
		t.Fatalf("expected at least one link with title 'Single unique task', got none in %q", titles)
	}

	for _, tc := range titles {
		if tc != "Single unique task" {
			t.Errorf("unique task link text %q should be just the title; no apart suffix expected, but got one", tc)
		}
		if strings.Contains(tc, "(added ") || strings.Contains(tc, "(due ") || strings.Contains(tc, " of ") {
			t.Errorf("unique task link %q must not contain any disambiguation suffix (timestamp, date, or ordinal)", tc)
		}
	}

	// No "(added ..." anywhere on the listing page in user-facing text.
	if strings.Contains(list, "(added ") {
		t.Fatalf("the task listing contains raw timestamp disambiguation '(added …)'")
	}
}
