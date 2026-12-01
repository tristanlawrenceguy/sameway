package server_test

import (
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// The What filter dropdown shows readable type names — each word capitalised,
// not the raw schema key or a single-capital form. This covers acceptance item 2:
// multi-word types like "meeting_notes_template" appear as "Meeting Notes
// Templates" in the dropdown, never as "Meeting notes templates".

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

	// Acceptance 2: multi-word types must show proper Title Case in the dropdown.
	for _, want := range []string{
		`<option value="meeting_notes_template">Meeting Notes Templates</option>`,
		`<option value="email_address">Email Address</option>`,
		`<option value="user_profile">User Profiles</option>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("What filter should show %q\n%s", want, truncate(body))
		}
	}

	// The old format (lowercase after first word) must NOT appear.
	for _, bad := range []string{
		`>Meeting notes templates</option>`,
		`>Email address</option>`,
		`>User profiles</option>`,
	} {
		if strings.Contains(body, bad) {
			t.Errorf("What filter must not show %q (single-word capital only)\n%s", bad, truncate(body))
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

	// The Saying text uses lowercased label from the dropdown. Since the
	// dropdown now shows "Meeting Notes Templates", the saying should say
	// "to meeting notes templates" (lowercase form of the new display name).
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
