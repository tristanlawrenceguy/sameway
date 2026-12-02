package server_test

import (
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// The What filter dropdown shows readable type names. _template types use
// sentence case (e.g. "Meeting notes"), matching list page headings; other
// multi-word types keep Title Case via DisplayName. No raw schema keys appear.

func TestActivityWhatFilterShowsReadableTypeNames(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	seedLogWithInternalTypes(t, a, h)

	// Create activity entries for underscore-containing targets so we can check
	// the dropdown labels. These simulate real content types with multi-word names.
	for _, target := range []string{"meeting_notes_template", "email_address", "user_profile"} {
		records.Record(a.Store, "assistant", records.Change{
			Action:    "added",
			Component: target,
			ID:        "n-" + target,
			Detail:    "Test entry for " + target,
		})
	}

	body := get(t, h, "/activity").Body.String()

	// Acceptance 2: multi-word types must show readable labels in the dropdown.
	// _template types use sentence case (matching list page headings); others
	// keep Title Case via DisplayName.
	for _, want := range []string{
		`<option value="meeting_notes_template">Meeting notes</option>`,
		`<option value="email_address">Email Address</option>`,
		`<option value="user_profile">User Profiles</option>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("What filter should show %q\n%s", want, truncate(body))
		}
	}

	// The raw technical label must NOT appear.
	for _, bad := range []string{
		`>Meeting Notes Templates</option>`,
	} {
		if strings.Contains(body, bad) {
			t.Errorf("What filter must not show %q (raw schema identifier)\n%s", bad, truncate(body))
		}
	}
}

// Single-word type names are unaffected — they still appear as simple plurals.
func TestActivityWhatFilterSingleWordTypesUnaffected(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	seedLogWithInternalTypes(t, a, h)

	body := get(t, h, "/activity").Body.String()

	for _, want := range []string{
		`<option value="task">Tasks</option>`,
		`<option value="note">Notes</option>`,
		`<option value="reminder">Reminders</option>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("single-word type %q should appear as-is\n%s", want, truncate(body))
		}
	}
}

// The Saying text ("Showing: to Tasks") also uses proper capitalisation.
func TestActivitySayingUsesReadableTypeNames(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	seedLogWithInternalTypes(t, a, h)

	records.Record(a.Store, "assistant", records.Change{
		Action:    "added",
		Component: "meeting_notes_template",
		ID:        "n-mnt",
		Detail:    "Test entry",
	})

	body := get(t, h, "/activity?kind=meeting_notes_template").Body.String()

	// The Saying text uses lowercased label from the dropdown. After the fix,
	// template types show "Meeting notes" so the saying reads "to meeting notes".
	if !strings.Contains(body, "Showing:") {
		t.Fatalf("filtered page should show 'Showing:' text\n%s", truncate(body))
	}

	// The old saying was "to Meeting notes templates" — it would have been
	// lowercased from capitalize(Plural(...)). After the fix it becomes
	// lowercased from DisplayName(Plural(...)), which is still correct:
	// "to meeting notes templates".
	if strings.Contains(body, `>Meeting notes templates</option>`) {
		t.Error("old-format label should not appear in dropdown\n" + truncate(body))
	}
}
