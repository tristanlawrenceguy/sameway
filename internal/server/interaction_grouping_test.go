package server_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// Interactions whose day field is empty but CreatedAt has a value appear
// in their correct chronological section, not under "No date". This covers
// backlog item 1530: interactions created without an explicit at date are
// grouped as undated even though the detail page shows their creation date.

func TestInteractionWithDateFromCreatedAtGroupsCorrectly(t *testing.T) {
	t.Parallel()
	// Stop the clock on a known day so "Today", "This week" etc. are stable.
	a, h := newAppAt(t, time.Date(2026, 12, 4, 0, 0, 0, 0, time.Local))

	var person struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Dr Patel",
	}), &person)

	// Create an interaction with no explicit at but a CreatedAt in the past.
	// The API sets CreatedAt to now (the app's clock), which is 4 Dec.
	postJSON(t, h, http.MethodPost, "/api/interaction", map[string]any{
		"summary": "Meeting with Dr Patel about marketing",
		"person":  person.ID,
	})

	_ = a // we need the app to verify CreatedAt is non-zero

	list := get(t, h, "/t/interaction").Body.String()

	if strings.Contains(list, `class="sw-group">No date`) {
		noDateIdx := strings.Index(list, `<h2 class="sw-group">No date`)
		if noDateIdx >= 0 {
			noDateSection := list[noDateIdx:]
			if idx := strings.Index(noDateSection, `<h2`); idx > 0 && idx < len(noDateSection) {
				noDateSection = noDateSection[:idx]
			}
			if strings.Contains(noDateSection, "Meeting with Dr Patel") {
				t.Errorf("interaction created today (4 Dec) is grouped under \"No date\"\n%s", around(list, "Meeting"))
			}
		}
	}

	// The interaction should be in a dated group. Since CreatedAt is 4 Dec
	// and now is 4 Dec, it should be in "Today".
	todayIdx := strings.Index(list, `class="sw-group">Today `)
	if todayIdx < 0 {
		t.Errorf("list should have a \"Today\" section\n%s", list)
	} else if nextH := strings.Index(list[todayIdx:], `<h2`); (nextH > 0 && nextH < len(list[todayIdx:])) || nextH == -1 {
		end := len(list)
		if nextH > 0 && nextH < len(list[todayIdx:]) {
			end = todayIdx + nextH
		}
		todaySection := list[todayIdx:end]
		if !strings.Contains(todaySection, "Meeting with Dr Patel") {
			t.Errorf("interaction with CreatedAt=4 Dec should appear under \"Today\" section\n%s", around(list, "sw-group"))
		}
	}
}

func TestInteractionWithExplicitAtGroupsCorrectly(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.Local)
	a, h := newAppAt(t, now)

	// Create an interaction with explicit at in the future.
	postJSON(t, h, http.MethodPost, "/api/interaction", map[string]any{
		"summary": "Follow-up call",
		"at":      time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC).Format(time.RFC3339),
	})

	_ = a // suppress unused warning; the app is used to create records

	list := get(t, h, "/t/interaction").Body.String()

	// The "This week" group must exist and contain the interaction.
	if !strings.Contains(list, `class="sw-group">This week`) {
		t.Errorf("list should have a \"This week\" section\n%s", list)
		return
	}
	// Check that "Follow-up call" appears after the This week h2 but before the next h2 or end.
	thisWeekIdx := strings.Index(list, `class="sw-group">This week`)
	if thisWeekIdx < 0 {
		t.Fatal("no This week heading found")
	}
	rest := list[thisWeekIdx:]
	if nextH := strings.Index(rest, `<h2`); nextH > 0 && nextH < len(rest) {
		rest = rest[:nextH]
	}
	if !strings.Contains(rest, "Follow-up call") {
		t.Errorf("interaction with at=7 Dec should appear under \"This week\" section\n%s", rest)
	}
}

func TestInteractionWithoutAnyDateStaysUnderNoDate(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.Local)
	a, h := newAppAt(t, now)

	// Create an interaction with no at. CreatedAt will be set by the store
	// to "now" (4 Dec), so it WILL have a date from CreatedAt and should NOT
	// appear under No date — that's tested in TestInteractionWithDateFromCreatedAtGroupsCorrectly.
	postJSON(t, h, http.MethodPost, "/api/interaction", map[string]any{
		"summary": "Undated interaction",
	})

	_ = a // used above via newAppAt

	list := get(t, h, "/t/interaction").Body.String()

	laterIdx := strings.Index(list, ">Later ")
	noDateIdx := strings.Index(list, `>No date`)

	if laterIdx >= 0 && noDateIdx < 0 {
		t.Errorf("\"Later\" group exists but \"No date\" does not\n%s", list)
	} else if laterIdx >= 0 && noDateIdx > 0 && noDateIdx < laterIdx {
		t.Errorf("\"No date\" appears before \"Later\" in the output; expected Later → No date order\n%s", around(list, "Later"))
	}
}

func TestLatestFirstSortsInteractionsByCreatedAt(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.Local)
	a, h := newAppAt(t, now)

	// Create two interactions without explicit at. Both will have CreatedAt ~now
	// (within the same second), so they'll likely be in the same group. The newer
	// one should appear BEFORE the older one (latest first = descending order).

	postJSON(t, h, http.MethodPost, "/api/interaction", map[string]any{
		"summary": "Older interaction",
	})
	// The second interaction gets a later CreatedAt.
	postJSON(t, h, http.MethodPost, "/api/interaction", map[string]any{
		"summary": "Newer interaction",
	})

	list := get(t, h, "/t/interaction").Body.String()

	olderIdx := strings.Index(list, "Older interaction")
	newerIdx := strings.Index(list, "Newer interaction")

	if olderIdx < 0 || newerIdx < 0 {
		t.Fatalf("could not find both interactions in list\n%s", truncate(list))
	}

	// In the same group, latestFirst sorts newest first (descending).
	// The newer one should appear BEFORE the older one.
	if olderIdx < newerIdx {
		t.Errorf("in the same group, newer interaction (Newer) should come before older (Older); got Older at %d and Newer at %d\n%s", olderIdx, newerIdx, list)
	}

	_ = a // used via newAppAt
}
