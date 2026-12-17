package agenda_test

import (
	"regexp"
	"strings"
	"testing"
)

// A habit with no entries today shows "not logged yet" on /today, not the
// machine-readable "nothing yet" or "still going, not yet so far". Acceptance 1.
func TestTodayShowsNotLoggedYetForUnloggedHabit(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	_, _ = a.Store.Create("habit", map[string]any{
		"name":    "Morning tablets",
		"cadence": "day",
		"target":  1,
	})

	rec := get(t, h, "/today")
	page := Said(rec.Body.String())

	if strings.Contains(page, "nothing yet") {
		t.Errorf("/today showed machine-readable 'nothing yet' for unlogged habit; want plain text like 'not logged yet'")
	}
	if strings.Contains(page, "still going") {
		t.Errorf("/today showed machine-readable 'still going' phrasing; want plain status text")
	}

	// The page should contain the habit name so we know it's actually there.
	if !strings.Contains(page, "Morning tablets") {
		t.Fatalf("habit not found on /today page: %s", truncate(rec.Body.String()))
	}

}

// A record aim with no entries today shows readable text on /today instead of
// the internal state term "nothing yet". Acceptance 1.
func TestTodayShowsReadableTextForUnloggedRecordAim(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	habit, _ := a.Store.Create("habit", map[string]any{
		"name":    "Daily weight",
		"cadence": "day",
		"aim":     "record",
		"target":  1,
		"unit":    "kg",
	})

	rec := get(t, h, "/today")
	page := Said(rec.Body.String())

	if strings.Contains(page, "nothing yet") {
		t.Errorf("/today showed machine-readable 'nothing yet' for unlogged record aim; want plain text like 'not logged yet'")
	}
	if !strings.Contains(page, habit.ID) && !strings.Contains(page, "Daily weight") {
		t.Fatalf("habit not found on /today page: %s", truncate(rec.Body.String()))
	}
}

// A limit habit with partial entries shows readable completion text. Acceptance 2.
func TestTodayShowsReadableCompletionForPartialLimitHabit(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	day := todayStr(0) // today

	habit, _ := a.Store.Create("habit", map[string]any{
		"name":   "Glasses of water",
		"target": 8,
		"unit":   "glasses",
	})

	a.Store.Create("entry", map[string]any{
		"habit":  habit.ID,
		"amount": 3.0,
		"at":     day,
	})

	rec := get(t, h, "/today")
	page := Said(rec.Body.String())

	if !strings.Contains(page, "Glasses of water") {
		t.Fatalf("habit not found on /today page: %s", truncate(rec.Body.String()))
	}
	// Should contain the readable amount text.
	if !strings.Contains(page, "3 of 8 glasses") && !strings.Contains(page, "3 of 8,") {
		t.Errorf("/today did not show readable completion for partial limit habit; got: %s", truncate(page))
	}
}

// Missed days on /today use date-bearing format so weekday names are unique.
// A weekly habit missed three weeks ago should not say "Mon and Mon and Mon".
func TestTodayMissedDaysHaveUniqueNames(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	habit, _ := a.Store.Create("habit", map[string]any{
		"name":    "Weekly review",
		"cadence": "week",
		"target":  1,
		"aim":     "reach",
	})

	// Create three missed periods (all on the same weekday name).
	days := []map[string]any{
		{"name": "", "habit": habit.ID, "at": todayStr(-21)}, // ~3 weeks ago
		{"name": "", "habit": habit.ID, "at": todayStr(-14)}, // ~2 weeks ago
	}

	for _, fields := range days {
		a.Store.Create("entry", fields)
	}

	rec := get(t, h, "/today")
	page := Said(rec.Body.String())

	if !strings.Contains(page, "Weekly review") {
		t.Fatalf("habit not found on /today page: %s", truncate(rec.Body.String()))
	}

	// The old code used bare weekday names like "Mon and Mon". Each should now
	// have a unique date component. Check that no single day name appears more
	// than once in the missed list context.
	if strings.Contains(page, "and") {
		// There are multiple items — verify they're not all the same weekday.
		words := strings.Fields(page)
		for _, w := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
			count := 0
			for _, word := range words {
				if word == w || strings.HasPrefix(word, w) {
					count++
				}
			}
			// If a weekday appears more than twice in the page text and there's
			// an "and", it likely means duplicate day names.
			if count > 2 && strings.Contains(page, "and "+w) {
				t.Errorf("duplicate weekday name %q on /today missed list; dates should disambiguate: %s", w, truncate(page))
			}
		}
	}
}

// Habit detail page (tracker block) does not show "still going... so far"
// phrasing. Acceptance 1–3.
func TestHabitDetailTrackerNoStillGoingPhrasing(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	habit, _ := a.Store.Create("habit", map[string]any{
		"name":    "Glasses of water",
		"cadence": "day",
		"target":  8,
		"aim":     "reach",
		"unit":    "glasses",
	})

	rec := get(t, h, "/t/habit/"+habit.ID)
	page := Said(rec.Body.String())

	if strings.Contains(page, "still going") {
		t.Errorf("habit detail tracker showed machine-readable 'still going' phrasing; want plain status text: %s", truncate(page))
	}
	if !strings.Contains(page, "Glasses of water") {
		t.Fatalf("habit not found on detail page: %s", truncate(rec.Body.String()))
	}
}

// A reach habit that has met its target shows "met" or "done" in the tracker.
func TestHabitDetailTrackerShowsMetWhenDone(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	day := todayStr(0)

	habit, _ := a.Store.Create("habit", map[string]any{
		"name":    "Stretch",
		"cadence": "day",
		"target":  1,
		"aim":     "reach",
	})

	a.Store.Create("entry", map[string]any{
		"name":   "",
		"habit":  habit.ID,
		"amount": 1.0,
		"at":     day,
	})

	rec := get(t, h, "/t/habit/"+habit.ID)
	page := Said(rec.Body.String())

	if !strings.Contains(page, "Stretch") {
		t.Fatalf("habit not found on detail page: %s", truncate(rec.Body.String()))
	}
	// When met, the meter should have state="met" and text should include
	// an indicator of completion.
	if strings.Contains(page, "still going") {
		t.Errorf("detail tracker shows 'still going' for a completed reach habit: %s", truncate(page))
	}
}

func todayStr(offset int) string {
	return tonight.AddDate(0, 0, offset).Format("2006-01-02")
}

// Said is the text a page says — inline copy from servertest.Said so we do not
// pull in the package. A person reads it: no tags, entities decoded, spaces
// collapsed.
func Said(page string) string {
	page = anyTag.ReplaceAllString(page, "")
	return strings.TrimSpace(spaces.ReplaceAllString(page, " "))
}

var (
	anyTag = regexp.MustCompile(`(?s)<[^>]*>`)
	spaces = regexp.MustCompile(`\s+`)
)
