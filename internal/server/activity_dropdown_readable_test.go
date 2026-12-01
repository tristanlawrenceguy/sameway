package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// The What filter dropdown shows human-readable, properly capitalised labels.
// No raw schema keys or technical names leak in. Covers acceptance items 3 and 4.

func TestActivityDropdownHasReadableLabels(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	records.Record(a.Store, "human", records.Change{Action: "created", Component: "task", ID: "t1", Detail: "Dig the pond"})
	records.Record(a.Store, "assistant", records.Change{Action: "added", Component: "note", ID: "n1", Detail: "Fern cuttings"})
	records.Record(a.Store, "human", records.Change{Action: "created", Component: "reminder", ID: "r1", Detail: "Water the plants"})

	body := get(t, h, "/activity").Body.String()

	for _, want := range []string{
		`<option value="task">Tasks</option>`,
		`<option value="note">Notes</option>`,
		`<option value="reminder">Reminders</option>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("dropdown should have %q\n%s", want, truncate(body))
		}
	}

	// Block components like "card" must NOT appear as options.
	for _, bad := range []string{`<option value="card">`, `>Cards</option>`} {
		if strings.Contains(body, bad) {
			t.Errorf("block component %q must not appear as a dropdown option\n%s", bad, truncate(body))
		}
	}
}

func TestActivityDropdownNoRawSchemaNames(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Add entries for every type that must be excluded from the dropdown.
	for _, comp := range []string{"conversation", "entry", "field", "type", "action"} {
		records.Record(a.Store, "system", records.Change{Action: "updated", Component: comp, ID: comp + "1", Detail: "test"})
	}

	// Also add a human-readable type so the dropdown has visible options.
	records.Record(a.Store, "human", records.Change{Action: "created", Component: "task", ID: "t1", Detail: "Dig the pond"})
	records.Record(a.Store, "human", records.Change{Action: "added", Component: "note", ID: "n1", Detail: "Fern cuttings"})

	body := get(t, h, "/activity").Body.String()

	// Extract just the options section of the dropdown.
	idx := strings.Index(body, `id="activity-kind"`)
	if idx == -1 {
		t.Fatal("could not find activity-kind select")
	}
	dropdownSection := body[idx:]

	for _, bad := range []string{
		">Conversations</option>", ">Entries</option>", ">Fields</option>",
		">Types</option>", ">Actions</option>", ">Settings</option>",
		">Other changes</option>", "ui.text", "llm.gpt4o",
	} {
		if strings.Contains(dropdownSection, bad) {
			t.Errorf("dropdown must not contain %q\n%s", bad, truncate(body))
		}
	}

	// Human-readable types should still be present.
	for _, want := range []string{`<option value="task">Tasks</option>`, `<option value="note">Notes</option>`} {
		if !strings.Contains(dropdownSection, want) {
			t.Errorf("human-readable label %q should appear in dropdown\n%s", want, truncate(body))
		}
	}

	wantStatus(t, get(t, h, "/activity"), http.StatusOK)
}

func TestActivityDropdownNoTechnicalNamesInHeading(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	for _, comp := range []string{"conversation", "entry", "field", "type", "action"} {
		records.Record(a.Store, "system", records.Change{Action: "updated", Component: comp, ID: comp + "1", Detail: "test"})
	}

	body := get(t, h, "/activity").Body.String()

	// The page heading/title should not contain raw schema identifiers.
	for _, bad := range []string{"conversation", "entry", "field", "ui.text", "llm.gpt4o"} {
		if strings.Contains(body, "<title>"+bad) || (strings.Contains(strings.ToLower(body), "activity:") && strings.Contains(body, ">"+bad+"</option>")) {
			t.Errorf("heading or dropdown must not leak %q\n%s", bad, truncate(body))
		}
	}

	wantStatus(t, get(t, h, "/activity"), http.StatusOK)
}
