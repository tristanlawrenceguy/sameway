package when

import (
	"strings"
	"testing"
	"time"
)

// IsDay treats timestamps within ±6 hours of midnight UTC as day-only, so
// agents that store bare dates with small offsets (e.g. T00:24:38Z) are not
// shown with a spurious "at 1:24am". It returns false for actual moments like
// T14:00:00Z. Covers acceptance item 1522 / goal 0168.
func TestIsDayTreatsNearMidnightAsADay(t *testing.T) {
	t.Parallel()
	cases := []struct {
		v    string
		want bool
	}{
		{"2026-09-27T00:00:00Z", true},  // exact midnight
		{"2026-09-27T00:24:38Z", true},  // small offset past midnight — the bug case
		{"2026-09-27T01:00:00Z", true},  // within ±6h east
		{"2026-09-27T05:00:00Z", true},  // boundary of ±6h window
		{"2026-09-27T14:00:00Z", false}, // actual moment — time should show
		{"2026-09-27T06:00:00Z", false}, // just outside ±6h east window
		{"2026-09-27T18:00:00Z", false}, // actual moment (evening UTC) — time shows
		{"2026-09-27T23:00:00Z", false}, // actual moment (night UTC) — time shows
		{"not-a-date", false},           // unparseable is not a day
	}
	for _, c := range cases {
		if got := IsDay(c.v); got != c.want {
			t.Errorf("IsDay(%q) = %v, want %v (acceptance 1522)", c.v, got, c.want)
		}
	}
}

// Relative renders a near-midnight stored value as a day-only label with no
// appended time component. Covers acceptance items 1 and 3.
func TestRelativeShowsNoTimeForNearMidnight(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 9, 17, 10, 30, 0, 0, time.UTC) // Thursday
	for _, c := range []struct{ v, want string }{
		{"2026-09-19T00:24:38Z", "Sat 19 Sep"},   // small offset past midnight → day
		{"2026-09-19T05:00:00Z", "Sat 19 Sep"},   // within ±6h east → day
		{"2026-09-17T00:24:38Z", "Today"},        // today with offset → no time
		{"2026-09-20T00:24:38Z", "Sun 20 Sep"},   // three days away → weekday+date
		{"2026-09-17T14:00:00Z", "Today at 2pm"}, // actual moment still shows time
	} {
		if got := Relative(c.v, now, false); got != c.want {
			t.Errorf("Relative(%q) = %q, want %q (acceptance 1522)", c.v, got, c.want)
		}
	}
}

// Full and Machine treat near-midnight values as day-only: no time appended.
func TestFullAndMachineForNearMidnight(t *testing.T) {
	t.Parallel()
	if got := Full("2026-10-05T00:24:38Z", time.Local, false); got != "Monday 5 October 2026" {
		t.Errorf("Full of near-midnight = %q, want no time component (acceptance 1522)", got)
	}
	if got := Machine("2026-10-05T00:24:38Z"); got != "2026-10-05" {
		t.Errorf("Machine of near-midnight = %q, want just date (acceptance 1522)", got)
	}
	if got := Machine("2026-10-05T14:00:00Z"); got != "2026-10-05T14:00:00Z" {
		t.Errorf("Machine of a moment = %q, want full RFC3339", got)
	}
	if got := Full("2026-10-05T14:00:00Z", time.Local, false); len(got) < 25 || !strings.Contains(got, "at") {
		t.Errorf("Full of a moment should have time component, got %q", got)
	}
}

// Stored returns day=true for near-midnight values so downstream code treats
// them as whole days. Covers acceptance item 2 (today listing).
func TestStoredTreatsNearMidnightAsDay(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 9, 17, 10, 30, 0, 0, time.UTC)
	for _, v := range []string{
		"2026-09-17T00:24:38Z", // today with offset
		"2026-09-18T05:00:00Z", // tomorrow within ±6h east
	} {
		got, day, ok := Stored(v, now)
		if !ok {
			t.Errorf("Stored(%q): ok=false, expected true (acceptance 1522)", v)
			continue
		}
		if !day {
			t.Errorf("Stored(%q): day=false, want true — treated as moment not day", v)
			continue
		}
		expected := v[:10] // "2006-01-02" portion
		if got.Format("2006-01-02") != expected {
			t.Errorf("Stored(%q) returned date %s, want %s", v, got.Format("2006-01-02"), expected)
		}
	}
}

// Actual moments like T14:00:00Z still show their time component everywhere.
func TestActualMomentsStillShowTime(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 9, 17, 10, 30, 0, 0, time.UTC)

	if got := Relative("2026-09-17T14:00:00Z", now, false); got != "Today at 2pm" {
		t.Errorf("Relative of T14:00 = %q, want \"Today at 2pm\" (acceptance 1522)", got)
	}
	if got := Machine("2026-09-17T14:00:00Z"); got != "2026-09-17T14:00:00Z" {
		t.Errorf("Machine of T14:00 = %q, want full RFC3339", got)
	}
	_, day, ok := Stored("2026-09-17T14:00:00Z", now)
	if !ok {
		t.Error("Stored of T14:00 failed to parse")
	}
	if day {
		t.Errorf("Stored of T14:00: day=true, want false (not a day)")
	}
}

// Pin treats near-midnight timestamps as whole days for repeat scheduling.
// Covers acceptance 1522: MONTHLY and YEARLY repeats should not convert time
// to local zone when the value is a day (near-midnight).
func TestPinTreatsNearMidnightAsDay(t *testing.T) {
	t.Parallel()
	loc := time.FixedZone("Tokyo", 9*3600) // UTC+9, so T23:00:00Z Sep 18 = 08:00 Sep 19

	// MONTHLY with near-midnight (T00:24 on Sep 18 = day-only).
	if got := Pin("FREQ=MONTHLY", "2026-09-18T00:24:38Z", loc); got != "FREQ=MONTHLY;BYMONTHDAY=18" {
		t.Errorf("Pin of near-midnight T00 MONTHLY = %q, want BYMONTHDAY=18 (acceptance 1522)", got)
	}

	if got := Pin("FREQ=MONTHLY", "2026-09-18T00:00:00Z", loc); got != "FREQ=MONTHLY;BYMONTHDAY=18" {
		t.Errorf("Pin of exact midnight MONTHLY = %q, want BYMONTHDAY=18", got)
	}

	// YEARLY with near-midnight.
	if got := Pin("FREQ=YEARLY", "2026-09-18T00:24:38Z", loc); got != "FREQ=YEARLY;BYMONTH=9;BYMONTHDAY=18" {
		t.Errorf("Pin of near-midnight T00 YEARLY = %q, want BYMONTHDAY=18 (acceptance 1522)", got)
	}

	if got := Pin("FREQ=YEARLY", "2026-09-18T00:00:00Z", loc); got != "FREQ=YEARLY;BYMONTH=9;BYMONTHDAY=18" {
		t.Errorf("Pin of exact midnight YEARLY = %q, want BYMONTHDAY=18", got)
	}

	// T23 is an actual moment (evening UTC), not near-midnight.
	if got := Pin("FREQ=MONTHLY", "2026-09-18T23:00:00Z", loc); got != "FREQ=MONTHLY;BYMONTHDAY=19" {
		t.Errorf("Pin of T23 MONTHLY = %q, want BYMONTHDAY=19 (converted to local zone)", got)
	}

	if got := Pin("FREQ=YEARLY", "2026-09-18T23:00:00Z", loc); got != "FREQ=YEARLY;BYMONTH=9;BYMONTHDAY=19" {
		t.Errorf("Pin of T23 YEARLY = %q, want BYMONTHDAY=19 (converted to local zone)", got)
	}
}

// KeepTime does not lock the time for near-midnight values. Covers acceptance 1522.
func TestKeepTimeTreatsNearMidnightAsDay(t *testing.T) {
	t.Parallel()
	loc := time.UTC
	if got := KeepTime("FREQ=DAILY", "2026-09-19T00:24:38Z", loc); got != "FREQ=DAILY" {
		t.Errorf("KeepTime of near-midnight = %q, want unchanged repeat (acceptance 1522)", got)
	}
	r := KeepTime("FREQ=DAILY", "2026-09-19T14:30:00Z", loc)
	if r == "FREQ=DAILY" {
		t.Errorf("KeepTime of a moment should return changed repeat, got unchanged")
	}
}

// start treats near-midnight timestamps as whole days (UTC, day=true). Covers 1522.
func TestStartTreatsNearMidnightAsDay(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 9, 17, 10, 30, 0, 0, time.UTC)

	ts, loc, day := start("2026-09-19T00:24:38Z", now)
	if !day {
		t.Errorf("start of near-midnight: day=false, want true (acceptance 1522)")
	}
	if loc != time.UTC {
		t.Errorf("start of near-midnight: zone=%v, want UTC", loc)
	}
	if ts.Year() != 2026 || ts.Month() != 9 || ts.Day() != 19 {
		t.Errorf("start of near-midnight returned date %s, want Sep 19", ts.Format("2006-01-02"))
	}

	if _, loc2, day2 := start("2026-09-19T00:00:00Z", now); !day2 {
		t.Error("start of exact midnight: day=false, want true")
	} else if loc2 != time.UTC {
		t.Errorf("start of exact midnight: zone=%v, want UTC", loc2)
	}

	if _, loc3, day3 := start("2026-09-19T14:00:00Z", now); day3 {
		t.Errorf("start of a moment: day=true, want false (acceptance 1522)")
	} else if loc3 != time.UTC {
		t.Errorf("start of a moment: zone=%v, want UTC", loc3)
	}
}
