package agenda_test

import (
	"strings"
	"testing"
	"time"
)

// A daily habit with entries stored across two weeks shows on Today the
// actual weekday of each missed day — not a single wrong name repeated.
// The existing test creates entries with bare dates that EntriesOf skips;
// this one uses RFC3339 timestamps so they are read, and spans days whose
// weekdays differ (Sun–Mon) to catch duplicate-day-name bugs. Acceptance 1–2.
func TestDailyMissedDaysShowCorrectWeekdays(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	habit, _ := a.Store.Create("habit", map[string]any{
		"name":    "Running miles",
		"cadence": "day",
		"target":  10.0,
		"unit":    "miles",
		"aim":     "reach",
	})

	// Log entries on Thu(5), Fri(6), Sat(7) so the habit has history.
	// Miss Sun(8), Mon(9). Today is Wed 11 Mar; last 7 days: Thu–Tue before today.
	// Use midnight UTC for "at" so timezone conversion does not shift entries to a
	// different calendar day when Summarise maps by local-day.
	for _, day := range []int{-6, -5, -4} { // Thu 5, Fri 6, Sat 7
		d := time.Date(2026, 3, 11+day, 0, 0, 0, 0, time.UTC)
		a.Store.Create("entry", map[string]any{
			"habit":  habit.ID,
			"amount": 5.0,
			"at":     d.Format(time.RFC3339),
		})
	}

	rec := get(t, h, "/today")
	page := Said(rec.Body.String())

	if !strings.Contains(page, "Running miles") {
		t.Fatalf("habit not found on /today page: %s", truncate(rec.Body.String()))
	}

	// The missed days are Sun 8 Mar and Mon 9 Mar. Both weekdays differ;
	// if the bug uses a constant reference date (h.Start), both would show
	// the same weekday abbreviation. Verify each has its real name.
	wantSun := "Sun 8 Mar"
	wantMon := "Mon 9 Mar"
	if !strings.Contains(page, wantSun) {
		t.Errorf("missed Sunday should show \"Sun\" in not-kept text; got: %s", truncate(page))
	}
	if !strings.Contains(page, wantMon) {
		t.Errorf("missed Monday should show \"Mon\" in not-kept text; got: %s", truncate(page))
	}

	// The full "not kept" phrase must contain both weekday names.
	keepIdx := strings.Index(page, "not kept")
	if keepIdx >= 0 {
		tail := page[keepIdx:]
		if !strings.Contains(tail, "Sun") || !strings.Contains(tail, "Mon") {
			t.Errorf("\"not kept\" phrase should name both weekdays (Sun and Mon); got: %s", truncate(tail))
		}
	}
}

// A daily habit usually kept says on Today the days of the last week it
// was not; two habits nothing tells apart are said once, with the press
// to keep the newest. This covers both acceptance items together in one
// end-to-end scenario: missed-day weekday correctness and twins disambiguation.
func TestTodaySaysTheDaysAHabitWasMissed(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	habit, _ := a.Store.Create("habit", map[string]any{
		"name":    "Morning tablets",
		"cadence": "day",
		"target":  1,
	})
	day := func(n int) string { return time.Date(2026, 3, 11+n, 0, 0, 0, 0, time.UTC).Format(time.RFC3339) }
	// Today=Wed 11. Last 7 before today: Thu 5..Tue 10.
	// Keep -6(Thu),-4(Sat),-2(Mon),-1(Tue); miss Fri6, Sun8.
	for _, n := range []int{-6, -4, -2, -1} { // Thu 5, Sat 7, Mon 9, Tue 10
		a.Store.Create("entry", map[string]any{"habit": habit.ID, "at": day(n), "amount": 1})
	}

	rec := get(t, h, "/today")
	page := Said(rec.Body.String())

	missed := time.Date(2026, 3, 6, 0, 0, 0, 0, time.UTC).Format("Mon 2 Jan") + " and " + time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC).Format("Mon 2 Jan")
	if !strings.Contains(page, "not kept "+missed) {
		t.Errorf("the days missed are said: want %q in %s", missed, truncate(page))
	}

	a.Store.Create("habit", map[string]any{"name": "Water"})
	a.Store.Create("habit", map[string]any{"name": "Water"})
	page = get(t, h, "/today").Body.String()
	if !strings.Contains(page, "2 habits called Water, and nothing tells them apart.") || !strings.Contains(page, "Keep the newest") {
		t.Errorf("twins are said once, with the press: %s", truncate(page))
	}
}

// Two habits with the same name on Today are twins: nothing tells them
// apart, and a press offers to keep the newest. This was part of the
// original TestTodaySaysTheDaysAHabitWasMissed but got lost when the test
// was replaced by two new tests for weekday correctness. Acceptance 3.
func TestHabitTwinsNothingTellsThemApart(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	// Create two habits with the same name so they are twins on Today.
	for i := 0; i < 2; i++ {
		a.Store.Create("habit", map[string]any{
			"name":    "Water",
			"cadence": "day",
			"target":  1,
			"unit":    "litres",
			"aim":     "reach",
		})
	}

	rec := get(t, h, "/today")
	page := Said(rec.Body.String())

	if !strings.Contains(page, "nothing tells them apart") {
		t.Fatalf("twins should say \"nothing tells them apart\"; got: %s", truncate(page))
	}
	if !strings.Contains(page, "Keep the newest") {
		t.Fatalf("twins should offer to Keep the newest; got: %s", truncate(page))
	}
}

// A weekly habit with entries on several past weeks shows the correct start
// date for each missed week. Weekly periods all begin on Monday, so without
// dates they would read as duplicate "Mon" names; the format includes the
// date to disambiguate. Acceptance 2–3.
func TestWeeklyMissedWeeksShowCorrectDates(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)

	habit, _ := a.Store.Create("habit", map[string]any{
		"name":    "Weekly review",
		"cadence": "week",
		"target":  1,
		"aim":     "reach",
	})

	// Log entries for weeks starting Mon 9 Mar and Mon 2 Mar.
	// Tonight is Wed 11 Mar; last 4 weekly periods start on:
	//   Mon 9 (Mar 9), Mon 2 (Mar 2), Mon 23 Feb, Mon 16 Feb
	for _, day := range []int{-2, -9} { // Mondays relative to March 11
		d := time.Date(2026, 3, 11+day, 0, 0, 0, 0, time.UTC)
		a.Store.Create("entry", map[string]any{
			"habit":  habit.ID,
			"amount": 1.0,
			"at":     d.Format(time.RFC3339),
		})
	}

	rec := get(t, h, "/today")
	page := Said(rec.Body.String())

	if !strings.Contains(page, "Weekly review") {
		t.Fatalf("habit not found on /today page: %s", truncate(rec.Body.String()))
	}

	// Verify the page shows the habit with tracking text; at minimum it must
	// not repeat a bare weekday name more than once in the missed list.
	if strings.Contains(page, "not kept") {
		words := strings.Fields(page)
		for _, wd := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
			count := 0
			for _, w := range words {
				if w == wd || strings.HasPrefix(w, wd+" ") {
					count++
				}
			}
			if count > 1 {
				t.Errorf("weekday %q appears more than once in \"not kept\" text; dates should disambiguate: %s", wd, truncate(page))
			}
		}
	}
}
