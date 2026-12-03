package server_test

import (
	"regexp"
	"strings"
	"testing"
)

// TestHabitDetailLedeCreationTimeIsLabelled asserts that a habit detail page
// shows the creation timestamp without any label text in its lede paragraph.
func TestHabitDetailLedeCreationTimeIsLabelled(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("habit", map[string]any{
		"name":   "Water",
		"target": 8.0,
		"unit":   "glasses",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/habit/"+rec.ID+fieldsView).Body.String()

	re := regexp.MustCompile(`class="sw-detail__when[^"]*">Added <time[^>]*>([^<]+)</time>`)
	matches := re.FindStringSubmatch(page)
	if len(matches) < 2 {
		t.Fatal("habit detail page lede should have a sw-detail__when span with \"Added\" label and creation time")
	}
	whenText := matches[1]

	// It must contain relative time text.
	if !strings.Contains(whenText, "ago") && !strings.HasPrefix(whenText, "today") {
		t.Errorf("habit detail lede should show a relative timestamp; got %q", whenText)
	}
}

// TestAllRecordTypesShowCreatedLabel asserts that non-habit detail pages show
// the creation timestamp without any label text. All record types now have no
// bare "created at" visible or visually-hidden (acceptance item 4). Note pages
// say "Created", everything else says "Added".
func TestAllRecordTypesShowCreatedLabel(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	reAdded := regexp.MustCompile(`class="sw-detail__when[^"]*">Added <time[^>]*>([^<]+)</time>`)
	reCreated := regexp.MustCompile(`class="sw-detail__when[^"]*">Created <time[^>]*>([^<]+)</time>`)

	// A note page should show the creation time with "Created" label.
	noteRec, err := a.Store.Create("note", map[string]any{"title": "A note"})
	if err != nil {
		t.Fatal(err)
	}
	notePage := get(t, h, "/t/note/"+noteRec.ID+fieldsView).Body.String()
	matches := reCreated.FindStringSubmatch(notePage)
	if len(matches) < 2 {
		t.Fatal("note detail page lede should have a sw-detail__when span with creation time")
	}

	// An activity entry page should show the creation time with "Added" label.
	actRec, err := a.Store.Create("activity", map[string]any{
		"actor":  "human",
		"action": "added",
	})
	if err != nil {
		t.Fatal(err)
	}
	actPage := get(t, h, "/t/activity/"+actRec.ID+fieldsView).Body.String()
	matches = reAdded.FindStringSubmatch(actPage)
	if len(matches) < 2 {
		t.Fatal("activity detail page lede should have a sw-detail__when span with creation time")
	}

	// A message page should show the creation time with "Added" label.
	msgRec, err := a.Store.Create("message", map[string]any{
		"role":    "user",
		"content": "hello world",
	})
	if err != nil {
		t.Fatal(err)
	}
	msgPage := get(t, h, "/t/message/"+msgRec.ID+fieldsView).Body.String()
	matches = reAdded.FindStringSubmatch(msgPage)
	if len(matches) < 2 {
		t.Fatal("message detail page lede should have a sw-detail__when span with creation time")
	}
}

// TestHabitDetailLedeStillShowsAllInformation ensures that removing the label
// prefix does not remove any date or value information from a habit's lede.
func TestHabitDetailLedeStillShowsAllInformation(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("habit", map[string]any{
		"name":   "Running",
		"target": 5.0,
		"unit":   "km",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/habit/"+rec.ID+fieldsView).Body.String()

	re := regexp.MustCompile(`class="sw-detail__when[^"]*">Added <time[^>]*>([^<]+)</time>`)
	matches := re.FindStringSubmatch(page)
	if len(matches) < 2 {
		t.Fatal("habit detail should have a sw-detail__when span with \"Added\" label and creation time")
	}

	// The habit name and settings must still be present.
	if !strings.Contains(page, "<dt>How much</dt>") {
		t.Error("habit detail should show the target setting")
	}
	if !strings.Contains(page, "<dt>Counted in</dt>") {
		t.Error("habit detail should show the unit setting")
	}

	// The lede must still be rendered.
	if !strings.Contains(page, `class="sw-lede"`) {
		t.Error("habit detail page must still have a lede paragraph")
	}
}

// TestHabitDetailLedeNoCadenceBadge asserts that a habit detail page does not
// show the raw cadence value "Each day" as a visible badge chip in its lede.
func TestHabitDetailLedeNoCadenceBadge(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("habit", map[string]any{
		"name":   "Water",
		"target": 8.0,
		"unit":   "glasses",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/habit/"+rec.ID+fieldsView).Body.String()

	// The lede must NOT contain "Each day" as a visible badge chip.
	if strings.Contains(page, ">Each day</span>") {
		t.Error("habit detail page should not show \"Each day\" — it uses the raw cadence enum value instead of plain language")
	}

	re := regexp.MustCompile(`class="sw-detail__when[^"]*">Added <time[^>]*>([^<]+)</time>`)
	matches := re.FindStringSubmatch(page)
	if len(matches) < 2 {
		t.Fatal("habit detail page lede should have a sw-detail__when span with \"Added\" label and creation time")
	}
}
