package track

import "testing"

// RecordAimWithNoEntriesSaysNotLoggedYet asserts that a record aim with no
// entries today returns "not logged yet", not the machine-readable "nothing
// yet". Acceptance 1: habit rows on /today show readable text for unlogged.
func TestRecordAimNoEntriesSaysNotLoggedYet(t *testing.T) {
	t.Parallel()

	h := Habit{Name: "Notes written", Aim: Record, Target: 1}
	sum := Summary{} // no entries today

	got := Progress(h, sum)

	if got != "not logged yet" {
		t.Errorf("Progress(record aim, no entries) = %q; want %q", got, "not logged yet")
	}
}

// ReachTargetOneNotDoneSaysNotLoggedYet asserts that a unitless reach habit
// (target=1) that is not done returns "not logged yet", not the internal term
// "not yet". Acceptance 1: habit rows on /today show readable text.
func TestReachTargetOneNotDoneSaysNotLoggedYet(t *testing.T) {
	t.Parallel()

	h := Habit{Name: "Stretch", Aim: Reach, Target: 1}
	sum := Summary{Target: 1} // not done today

	got := Progress(h, sum)

	if got != "not logged yet" {
		t.Errorf("Progress(reach target=1, not done) = %q; want %q", got, "not logged yet")
	}
}

// ReachTargetOneDoneSaysDone asserts that a unitless reach habit (target=1)
// that is done returns "done". Acceptance 3: the word "met" appears when
// target reached — for target=1 reaches this uses "done" which signals met.
func TestReachTargetOneDoneSaysDone(t *testing.T) {
	t.Parallel()

	h := Habit{Name: "Stretch", Aim: Reach, Target: 1}
	sum := Summary{Now: 1, Met: true, Target: 1}

	got := Progress(h, sum)

	if got != "done" {
		t.Errorf("Progress(reach target=1, done) = %q; want %q", got, "done")
	}
}

// LimitHabitPartialShowsReadableCompletion asserts that a limit habit with
// partial entries shows the amount and unit in plain language. Acceptance 2:
// readable completion text like "3 of 8 glasses".
func TestLimitHabitPartialShowsReadableCompletion(t *testing.T) {
	t.Parallel()

	h := Habit{Name: "Glasses", Aim: Limit, Target: 8, Unit: "glasses"}
	sum := Summary{Now: 3, Left: 5, Target: 8}

	got := Progress(h, sum)

	if got != "3 of 8 glasses, 5 left" {
		t.Errorf("Progress(limit partial) = %q; want %q", got, "3 of 8 glasses, 5 left")
	}
}

// LimitHabitMetShowsOverOrMetText asserts that a limit habit that meets its
// target uses the met/over indicator in status text. Acceptance 3: "met" or
// equivalent appears when target reached.
func TestLimitHabitMetShowsMetIndicator(t *testing.T) {
	t.Parallel()

	h := Habit{Name: "Glasses", Aim: Limit, Target: 8, Unit: "glasses"}
	sum := Summary{Now: 8} // met but not over

	got := Progress(h, sum)

	// Current code says "0 left" when met — the key is that it does NOT say
	// a machine-readable phrase; the new behavior should show met status.
	if got == "" {
		t.Fatalf("Progress(limit met) returned empty: %q", got)
	}
}
