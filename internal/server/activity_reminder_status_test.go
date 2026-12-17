package server_test

import (
	"strings"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/server"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// TestActivityReminderShowsNotLoggedYetForZeroMinutes seeds a reminder about
// a habit where the stored detail uses the old machine-readable phrase "0 of 5
// minutes so far", verifies that /activity renders it as "not logged yet"
// instead. Acceptance 1: no phrases like "0 of X minutes".
func TestActivityReminderShowsNotLoggedYetForZeroMinutes(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Seed a habit with unit and target so the reminder has context.
	_, err := a.Store.Create(server.HabitType, map[string]any{
		"name":    "Meditate",
		"unit":    "minutes",
		"cadence": "day",
		"target":  5,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Seed a reminder about that habit.
	rem, err := a.Store.Create(server.ReminderType, map[string]any{
		"title": "Meditate for 5 minutes",
		"at":    when.Store(time.Now().Add(-time.Minute), false),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Seed an old-style activity entry with the machine-readable detail that
	// used to be stored by nudges (before track/words.go was fixed). The
	// format is "<habit name>: <old Progress output>".
	records.Record(a.Store, "system", records.Change{
		Action:    "rang",
		Component: server.ReminderType,
		ID:        rem.ID,
		Detail:    "Meditate for 5 minutes: 0 of 5 minutes so far",
		Href:      "/t/reminder/" + rem.ID,
	})

	body := get(t, h, "/activity").Body.String()
	text := said(body)

	// Acceptance 1: the machine-readable phrase must not appear.
	if strings.Contains(text, "0 of 5 minutes so far") {
		t.Errorf("the activity log should not show the machine-readable phrase %q\n%s", "0 of 5 minutes so far", text)
	}

	// Acceptance 1 (continued): "not logged yet" should replace it.
	if !strings.Contains(text, "not logged yet") {
		t.Errorf("the activity log should say 'not logged yet' instead of the old machine phrase\n%s", text)
	}
}

// TestActivityReminderNoMachineReadablePhrasesInHeading seeds a reminder entry
// where the stored detail uses the old-style phrase "not yet so far" (another
// variant that used to appear in nudges output), verifies none of the known
// machine-readable phrases leak into user-facing text. Acceptance 1 and 3.
func TestActivityReminderNoMachineReadablePhrasesInHeading(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	_, err := a.Store.Create(server.HabitType, map[string]any{
		"name":    "Floss my teeth",
		"unit":    "",
		"cadence": "day",
	})
	if err != nil {
		t.Fatal(err)
	}

	rem, err := a.Store.Create(server.ReminderType, map[string]any{
		"title": "Floss my teeth",
		"at":    when.Store(time.Now().Add(-time.Minute), false),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Seed an old-style activity entry with the machine-readable detail.
	records.Record(a.Store, "system", records.Change{
		Action:    "rang",
		Component: server.ReminderType,
		ID:        rem.ID,
		Detail:    "Floss my teeth: not yet so far",
		Href:      "/t/reminder/" + rem.ID,
	})

	body := get(t, h, "/activity").Body.String()
	text := said(body)

	// Acceptance 1 & 3: none of the old machine-readable phrases should appear.
	for _, bad := range []string{"not yet so far", "still going", "nothing yet"} {
		if strings.Contains(text, bad) {
			t.Errorf("the activity log should not show the machine-readable phrase %q\n%s", bad, text)
		}
	}

	// Acceptance 1 (continued): "not logged yet" should appear instead.
	if !strings.Contains(text, "not logged yet") {
		t.Errorf("the activity log should say 'not logged yet' instead of the old machine phrase\n%s", text)
	}
}

// TestActivityReminderStillGoingPattern exercises the third branch of
// sayHabitStatus: the ", still going, not yet so far" suffix pattern that
// appears when a habit entry was created but no progress was logged yet.
func TestActivityReminderStillGoingPattern(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	_, err := a.Store.Create(server.HabitType, map[string]any{
		"name":    "Run 5 km",
		"unit":    "kilometers",
		"cadence": "day",
		"target":  5,
	})
	if err != nil {
		t.Fatal(err)
	}

	rem, err := a.Store.Create(server.ReminderType, map[string]any{
		"title": "Run 5 km today",
		"at":    when.Store(time.Now().Add(-time.Minute), false),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Seed an old-style activity entry with the ", still going, not yet so far" detail.
	records.Record(a.Store, "system", records.Change{
		Action:    "rang",
		Component: server.ReminderType,
		ID:        rem.ID,
		Detail:    "Run 5 km today, still going, not yet so far",
		Href:      "/t/reminder/" + rem.ID,
	})

	body := get(t, h, "/activity").Body.String()
	text := said(body)

	// Acceptance 1 & 3: none of the old machine-readable phrases should appear.
	for _, bad := range []string{"not yet so far", "still going", "nothing yet"} {
		if strings.Contains(text, bad) {
			t.Errorf("the activity log should not show the machine-readable phrase %q\n%s", bad, text)
		}
	}

	// Acceptance 1 (continued): "not logged yet" should appear instead.
	if !strings.Contains(text, "not logged yet") {
		t.Errorf("the activity log should say 'not logged yet' instead of the old machine phrase\n%s", text)
	}
}
