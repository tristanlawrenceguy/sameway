package server_test

import (
	"strings"
	"testing"
)

// TestNoCreatedAtLabelInWhenMadeSpan asserts that the creation time line on
// record detail pages does not contain any bare "created at", "Created at", or
// "Created" label text — visible or visually-hidden. The <time> element with
// the relative timestamp must still be present.
// Acceptance item 1–2: no visible label, timestamp preserved.
func TestNoCreatedAtLabelInWhenMadeSpan(t *testing.T) {
	t.Parallel()

	records := []struct {
		typ    string
		title  string
		fields map[string]any
	}{
		{"note", "Meeting notes", nil},
		{"action", "Sync data", nil},
		{"file", "Readme.txt", nil},
	}

	// Task is not tested here — it no longer carries a whenMade span (goals 0121/0341; task 0999).
	// Entry is tested separately (TestEntryDetailNoWhenMadeSpan) because entries
	// do not show a whenMade span — the "Logged …" chip from the glance provides
	// this time information with its label instead.

	for _, rec := range records {
		t.Run(rec.typ, func(t *testing.T) {
			a, h := newApp(t)

			fields := map[string]any{"title": rec.title}
			if rec.fields != nil {
				for k, v := range rec.fields {
					fields[k] = v
				}
			}
			r, err := a.Store.Create(rec.typ, fields)
			if err != nil {
				t.Fatal(err)
			}

			page := get(t, h, "/t/"+rec.typ+"/"+r.ID).Body.String()
			whenMadeContent := extractWhenMadeSpan(page)

			// The whenMade span must not contain any form of "created at" label.
			lower := strings.ToLower(whenMadeContent)
			if strings.Contains(lower, "created at ") {
				t.Errorf("%s detail page must not contain \"created at\" in the whenMade area; got:\n%s", rec.typ, whenMadeContent)
			}
			if strings.Contains(lower, ">created") || strings.Contains(lower, "<span") {
				t.Errorf("%s detail page must not contain a bare \"Created\" or sw-visually-hidden span in the whenMade area; got:\n%s", rec.typ, whenMadeContent)
			}

			// The <time> element must still be present with human-readable text.
			if !strings.Contains(whenMadeContent, "<time") || !strings.Contains(whenMadeContent, `datetime="`) {
				t.Errorf("%s detail page lede should have a <time> element in the whenMade span; got:\n%s", rec.typ, whenMadeContent)
			}

			// The outer whenMade structure must still exist.
			if !strings.Contains(page, `class="sw-detail__when sw-muted sw-small"`) {
				t.Errorf("%s detail page lede should have a sw-detail__when span with muted styling", rec.typ)
			}
		})
	}
}

// TestEntryDetailNoWhenMadeSpan asserts that an entry detail page does not show
// a whenMade span — the "Logged …" chip from the glance provides the time
// information with its own label, so a second creation-time timestamp would be
// redundant and unlabelled. Acceptance item of task 0341.
func TestEntryDetailNoWhenMadeSpan(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	habitRec, err := a.Store.Create("habit", map[string]any{
		"name":   "Exercise",
		"target": 1.0,
	})
	if err != nil {
		t.Fatal(err)
	}

	entryRec, err := a.Store.Create("entry", map[string]any{
		"habit":  habitRec.ID,
		"at":     "2026-10-02T04:32:00Z",
		"amount": 3.0,
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/entry/"+entryRec.ID).Body.String()

	// The entry's time is shown only in the "Logged …" glance chip.
	if !strings.Contains(page, ">Logged") {
		t.Error("entry detail page lede should show \"Logged\" from the glance chip")
	}

	// No separate creation timestamp span exists on entry pages.
	if strings.Contains(page, `class="sw-detail__when`) {
		t.Error("entry detail page must not have a sw-detail__when span (creation time is in the Logged chip)")
	}
}

// TestInteractionDetailNoWhenMadeSpan asserts that an interaction detail page's
// lede does not contain a sw-detail__when span — the glance "Happened …" chip
// already provides a labelled time. A second bare date with no context confuses
// screen reader users who hear two <time> elements with no label between them.
// Acceptance items 3, 4.
func TestInteractionDetailNoWhenMadeSpan(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("interaction", map[string]any{
		"summary": "Lunch with Priya",
		"at":      "2026-10-15T13:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/interaction/"+rec.ID).Body.String()

	// The sw-detail__when span must be absent — the glance chip shows
	// "Happened …" with clear context.
	if strings.Contains(page, `class="sw-detail__when`) {
		t.Error("interaction detail page lede must not have a sw-detail__when span (creation time is redundant with Happened chip)")
	}

	// No "created at", "Added", or other bare label should appear in the lede.
	lower := strings.ToLower(page)
	if strings.Contains(lower, "created at ") {
		t.Error("interaction detail page must not contain \"created at\" in the lede")
	}
}

// TestPersonDetailNoCreatedAtLabel asserts that a person detail page's lede does not
// contain a whenMade span — the creation date is removed for persons, like entries,
// reminders and tasks, since the glance count fact already provides "last contacted"
// with its context. Acceptance item of task 0341.
func TestPersonDetailNoCreatedAtLabel(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("person", map[string]any{
		"name": "Priya",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/person/"+rec.ID).Body.String()

	// Persons do not show a whenMade span (creation date); the glance count fact's
	// "last contacted" info is more useful and already has context.
	if strings.Contains(page, `class="sw-detail__when`) {
		t.Error("person detail page lede must not have a sw-detail__when span — the count fact already shows last-contacted date")
	}

	// Verify no "created at" label exists either.
	lower := strings.ToLower(page)
	if strings.Contains(lower, "created at ") {
		t.Error("person detail page must not contain \"created at\" in the lede")
	}
}

// TestEventDetailNoWhenMadeSpan asserts that an event detail page's lede does not
// contain a sw-detail__when span — the glance "Starts …" chip already provides a
// labelled time. A second bare date with no context confuses screen reader users.
// Acceptance items 2, 4.
func TestEventDetailNoWhenMadeSpan(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("event", map[string]any{
		"title": "Team standup",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/event/"+rec.ID).Body.String()

	// The sw-detail__when span must be absent — the glance chip shows
	// "Starts …" with clear context.
	if strings.Contains(page, `class="sw-detail__when`) {
		t.Error("event detail page lede must not have a sw-detail__when span (creation time is redundant with Starts chip)")
	}

	// No "created at", "Added", or other bare label should appear in the lede.
	lower := strings.ToLower(page)
	if strings.Contains(lower, "created at ") {
		t.Error("event detail page must not contain \"created at\" in the lede")
	}
}

// TestEmailDetailNoWhenMadeSpan asserts that an email detail page's lede does not
// contain a sw-detail__when span — the creation timestamp is redundant because
// the glance "Received …" chip already provides a labelled time. This matches how
// task, entry, reminder and person pages were fixed (goal 0123). Acceptance items 1, 4.
func TestEmailDetailNoWhenMadeSpan(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("email", map[string]any{
		"subject": "Meeting tomorrow",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/email/"+rec.ID).Body.String()

	// The sw-detail__when span must be absent — the glance chip shows
	// "Received …" with clear context.
	if strings.Contains(page, `class="sw-detail__when`) {
		t.Error("email detail page lede must not have a sw-detail__when span (creation time is redundant with Received chip)")
	}

	// No "created at", "Added", or other bare label should appear in the lede.
	lower := strings.ToLower(page)
	if strings.Contains(lower, "created at ") {
		t.Error("email detail page must not contain \"created at\" in the lede")
	}
}
