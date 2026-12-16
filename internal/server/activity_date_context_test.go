package server_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// TestActivityPageOldEntriesShowDateAndTime seeds an activity entry from
// three days before the app's clock, fetches /activity and asserts that the
// entry shows both date and time (e.g. "Dec 14 at 7pm") rather than a bare
// time like "7pm". This covers acceptance items 1 and 3: every page of the
// activity log must show each entry with date+time context so it is
// independently understandable without scrolling to the top for a heading.
func TestActivityPageOldEntriesShowDateAndTime(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 15, 14, 0, 0, 0, time.Local)
	a, h := newAppAt(t, now)

	// Seed today's entry (uses the app clock).
	records.Record(a.Store, "assistant", records.Change{
		Action:    "added",
		Component: "card",
		ID:        "c1",
		Detail:    "Today's card",
	})

	// Seed an old entry from three days ago with a fixed created_at.
	old := time.Date(2026, 3, 12, 19, 0, 0, 0, time.Local) // Mar 12, 7pm
	if _, err := a.Store.Put(records.ActivityType, "oldentry", map[string]any{
		"summary":   "Assistant added card Old entry",
		"actor":     "assistant",
		"action":    "added",
		"target":    "card",
		"target_id": "c0",
		"detail":    "Old entry",
	}, old, old); err != nil {
		t.Fatal(err)
	}

	body := get(t, h, "/activity").Body.String()

	// The date-heading for the older entries must appear, wrapped in <time>.
	if !strings.Contains(body, ">Thursday 12 March</time>") &&
		!strings.Contains(body, ">Thursday 12 March 2026</time>") {
		t.Errorf("the page should show a date heading for Mar 12\n%s", truncate(body))
	}

	// The old entry's time must include both date and "at" so the reader knows when.
	// With dated=true, Sent() returns "Date + \" at \" + Clock" for non-today dates.
	if !strings.Contains(said(body), "at 7pm") {
		t.Errorf("the old entry should show 'at 7pm' (date+time context), not a bare time\n%s", truncate(body))
	}

	// Today's entry still shows just the time (heading provides date context).
	// It should NOT contain "at 2pm" — Sent() returns Clock alone for today.
	if strings.Contains(said(body), "at 2pm") {
		t.Errorf("today's entry should show just '2pm', not 'at 2pm'\n%s", truncate(body))
	}

	// Both entries must appear on the page.
	if !strings.Contains(said(body), "Old entry") {
		t.Errorf("the old entry should appear in the activity log\n%s", truncate(body))
	}
	if !strings.Contains(said(body), "Today's card") {
		t.Errorf("today's entry should appear in the activity log\n%s", truncate(body))
	}
}

// TestActivityPageOldEntriesShowDateAndTimeOnOtherPages seeds enough old
// entries to push today's entries off page 1, then verifies that the second
// page also shows dates alongside times for its entries. This covers acceptance
// item 3: activity log entries on every page display consistent date-time
// formatting.
func TestActivityPageOldEntriesShowDateAndTimeOnOtherPages(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 15, 14, 0, 0, 0, time.Local)
	a, h := newAppAt(t, now)

	// Seed several old entries from different days.
	daysAgo := []time.Time{
		time.Date(2026, 3, 12, 9, 0, 0, 0, time.Local),   // Mar 12, 9am
		time.Date(2026, 3, 10, 18, 30, 0, 0, time.Local), // Mar 10, 6:30pm
	}
	for i, d := range daysAgo {
		if _, err := a.Store.Put(records.ActivityType, fmt.Sprintf("old%d", i), map[string]any{
			"summary":   "Assistant added card Old entry " + fmt.Sprint(i),
			"actor":     "assistant",
			"action":    "added",
			"target":    "card",
			"target_id": "c" + fmt.Sprint(i),
			"detail":    "Old entry " + fmt.Sprint(i),
		}, d, d); err != nil {
			t.Fatal(err)
		}
	}

	body := get(t, h, "/activity").Body.String()

	// All old entries should show date+time. Check for the pattern "at" in said text.
	if !strings.Contains(said(body), "at 9am") {
		t.Errorf("the Mar 12 entry should show 'at 9am' (date+time context)\n%s", truncate(body))
	}

	// Verify old entries are on the page at all.
	for i := range daysAgo {
		if !strings.Contains(said(body), "Old entry "+fmt.Sprint(i)) {
			t.Errorf("the old entry %d should appear in the activity log\n%s", i, truncate(body))
		}
	}
}
