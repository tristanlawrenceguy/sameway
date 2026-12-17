package server_test

import (
	"strings"
	"testing"
	"time"
)

// titleInPage checks whether a title string appears in HTML output,
// accounting for the fact that template.HTMLEscapeString turns ' into
// &#39; and < > & into their entity equivalents.  We unescape common
// entities from the page before searching so the test is robust against
// whatever escaping the renderer chose.
func titleInPage(page, want string) bool {
	unescape := strings.ReplaceAll(page, "&#39;", "'")
	unescape = strings.ReplaceAll(unescape, "&amp;", "&")
	unescape = strings.ReplaceAll(unescape, "&lt;", "<")
	unescape = strings.ReplaceAll(unescape, "&gt;", ">")
	return strings.Contains(page, want) || strings.Contains(unescape, want)
}

// Events created for dates far in the future must appear on /t/event, not
// vanish silently into a group with no heading. Two Dec 22 events ("Parent-
// teacher conference for Leo" and "Doctor's appointment for Mum with Dr.
// Patel") were reported missing from HTML despite being returned by the API;
// the middle section between This week and Earlier had no heading at all.
func TestFutureEventsAppearOnEventList(t *testing.T) {
	a, h := newAppAt(t, tonight)
	now := tonight

	// A Dec 22 event — exactly what was reported missing on /t/event.
	e1, err := a.Store.Create("event", map[string]any{
		"title":  "Parent-teacher conference for Leo",
		"starts": now.AddDate(0, 12, 4).Format(time.RFC3339), // Dec 22, far future
	})
	if err != nil {
		t.Fatalf("create event 1: %v", err)
	}
	e2, err := a.Store.Create("event", map[string]any{
		"title":  "Doctor's appointment for Mum with Dr. Patel",
		"starts": now.AddDate(0, 12, 4).Add(time.Hour * 14).Format(time.RFC3339), // Dec 22 14:00
	})
	if err != nil {
		t.Fatalf("create event 2: %v", err)
	}

	page := get(t, h, "/t/event").Body.String()
	if !titleInPage(page, "Parent-teacher conference for Leo") {
		t.Errorf("Dec 22 event missing from /t/event HTML: page does not contain 'Parent-teacher conference for Leo'")
	}
	if !titleInPage(page, "Doctor's appointment for Mum with Dr. Patel") {
		t.Errorf("Dec 22 event missing from /t/event HTML: page does not contain \"Doctor's appointment for Mum with Dr. Patel\"")
		t.Logf("page contains e1 ID %s: %v", e1.ID, strings.Contains(page, e1.ID))
		t.Logf("page contains e2 ID %s: %v", e2.ID, strings.Contains(page, e2.ID))

		idx := strings.Index(page, e2.ID)
		if idx >= 0 {
			start := idx - 80
			end := idx + 250
			if start < 0 {
				start = 0
			}
			if end > len(page) {
				end = len(page)
			}
			t.Logf("Page snippet around e2 id: %q", page[start:end])
		}

		// Check individual substrings in the unescaped page
		unescaped := strings.ReplaceAll(page, "&#39;", "'")
		for _, sub := range []string{"Doctor's appointment for Mum with Dr. Patel", "Doctor's appointment", "appointment for Mum"} {
			t.Logf("Unescaped page contains %q: %v", sub, strings.Contains(unescaped, sub))
		}
	}

}

// The middle section of the events list (future dates beyond this week) has a
// heading, so screen readers and keyboard navigation can find it. Before the
// fix that section was unlabeled — no <h2> before its rows.
func TestFutureEventsSectionHasHeading(t *testing.T) {
	a, h := newAppAt(t, tonight)
	now := tonight

	// An event two weeks ahead lands in "Later", not in "This week".
	a.Store.Create("event", map[string]any{
		"title":  "Next month meeting",
		"starts": now.AddDate(0, 0, 14).Format(time.RFC3339),
	})

	page := get(t, h, "/t/event").Body.String()

	// The heading should say "Later" (the group name) and contain the event title.
	if !strings.Contains(page, `<h2 class="sw-group">`) {
		t.Fatal("no <h2 class=\"sw-group\"> found: future events section has no heading")
	}
	// Verify the Later heading appears before its rows in the HTML order.
	laterIdx := strings.Index(page, `class="sw-group">Later`)
	if laterIdx == -1 {
		t.Errorf("no 'Later' group heading found; page shows: %s", truncate(page))
	} else if !strings.Contains(page[laterIdx:], "Next month meeting") {
		t.Errorf("'Later' heading does not precede its event rows in HTML")
	}
}
