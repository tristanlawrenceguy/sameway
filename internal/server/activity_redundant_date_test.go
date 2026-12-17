package server_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// TestActivityEntryHeadingStripsRedundantDateTime checks that when two
// activity entries share the same name and are told apart only by time, their
// headings do not contain the redundant "(at Mon 5 January at 10:32am)"
// parenthetical date-time suffix. The <time> element below each entry still
// shows full date+time unchanged. (Acceptance items 1 and 2.)
func TestActivityEntryHeadingStripsRedundantDateTime(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Fix the clock so we can control timestamps precisely.
	now := time.Date(2025, 9, 21, 21, 32, 0, 0, time.Local) // wall clock: deterministic test time
	var tick int64
	a.Store.Clock = func() time.Time { return now.Add(time.Duration(tick) * time.Second) }

	// Create two activity entries with identical names and no target_id,
	// but different timestamps. This triggers the time-based apart path in
	// entriesApart(), which currently adds "(at Mon 21 Sep at 9:32pm)" to the
	// context prop — duplicating the <time> element below each entry.
	r1 := records.Record(a.Store, "assistant", records.Change{
		Action:    "created",
		Component: "task",
		ID:        "", // no target_id means apart falls through to time-based words
		Detail:    "Call the plumber",
	})
	tick++ // advance clock by 1 second so r2 gets a different timestamp

	r2 := records.Record(a.Store, "assistant", records.Change{
		Action:    "created",
		Component: "task",
		ID:        "",
		Detail:    "Call the plumber",
	})

	if r1 == "" || r2 == "" {
		t.Fatal("failed to create activity entries")
	}

	body := get(t, h, "/activity").Body.String()

	// The headings must NOT contain the redundant "(at ...)" parenthetical.
	if strings.Contains(body, "<span class=\"sw-visually-hidden\"> (at ") {
		t.Errorf("activity entry headings must not contain redundant \"(at ...)\" parenthetical date-time\n\nThe heading should read like \"Assistant created note test note 1\", not \"Assistant created note test note 1 (at Mon 21 Sep at 9:32pm)\"\n\ngot body:\n%s", truncate(body))
	}

	// The <time> element must still show full date+time for accessibility.
	if !strings.Contains(body, `<time`) {
		t.Errorf("activity entries must still include a <time> element showing the full date and time\n\ngot body:\n%s", truncate(body))
	}

	// The headings should say "Assistant created note" without any parenthetical.
	if !strings.Contains(body, `sw-event__heading`) {
		t.Errorf("activity entries must have an h3 with class sw-event__heading\n\ngot body:\n%s", truncate(body))
	}

	// The summary sentence should appear in the heading text without "(at ...)" suffix.
	summary := "Assistant created task Call the plumber"
	if !anyH3Says(body, summary) {
		t.Errorf("activity entry heading should say %q\n\nwant: %s\n\ngot body:\n%s", summary, summary, truncate(body))
	}
}
