package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// The What filter shows human-readable labels for _template types.
// Covers acceptance items 1 and 3 of the task: "Meeting notes" instead of
// "Meeting Notes Templates", and no raw schema identifiers in the dropdown.

func TestActivityWhatFilterTemplateTypeShowsHumanLabel(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Seed an activity entry for the _template type so it appears in the log.
	id := records.Record(a.Store, "assistant", records.Change{
		Action:    "added",
		Component: "meeting_notes_template",
		ID:        "n-mnt1",
		Detail:    "Meeting notes created",
	})
	if id == "" {
		t.Fatal("records.Record returned empty ID — entry was not created")
	}

	all, err := a.Store.List("activity", store.ListOptions{})
	if err != nil {
		t.Fatalf("list activity failed: %v", err)
	}
	for _, e := range all {
		target, _ := e.Fields["target"].(string)
		t.Logf("activity record id=%s target=%q", e.ID, target)
	}

	body := get(t, h, "/activity").Body.String()

	// Acceptance 1: the dropdown must show "Meeting notes" for this type,
	// not the raw schema identifier or any technical name.
	if !strings.Contains(body, `<option value="meeting_notes_template">Meeting notes</option>`) {
		t.Errorf("What filter should show \"Meeting notes\" for meeting_notes_template\n%s", truncate(body))
	}

	// The old technical label must NOT appear — acceptance 3: no raw identifiers.
	if strings.Contains(body, ">Meeting Notes Templates</option>") {
		t.Error("What filter must not show the raw schema identifier \"Meeting Notes Templates\"\n" + truncate(body))
	}

	wantStatus(t, get(t, h, "/activity"), http.StatusOK)
}

// The _template suffix stripping does not affect other types' labels.
func TestActivityWhatFilterNonTemplateTypesUnaffected(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	records.Record(a.Store, "human", records.Change{Action: "created", Component: "task", ID: "t1"})
	records.Record(a.Store, "assistant", records.Change{Action: "added", Component: "note", ID: "n1"})

	body := get(t, h, "/activity").Body.String()

	for _, want := range []string{
		`<option value="task">Tasks</option>`,
		`<option value="note">Notes</option>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("non-template type %q should appear unchanged\n%s", want, truncate(body))
		}
	}

	// A _template type's raw technical label must not appear when it is present.
	records.Record(a.Store, "assistant", records.Change{
		Action:    "added",
		Component: "meeting_notes_template",
		ID:        "n-mnt2",
		Detail:    "Another note",
	})

	bodyAll := get(t, h, "/activity").Body.String()

	// After the fix the label is "Meeting notes" (lowercase n), not "Meeting Notes Templates".
	if strings.Contains(bodyAll, ">Meeting Notes Templates</option>") {
		t.Error("raw technical label \"Meeting Notes Templates\" must not appear\n" + truncate(bodyAll))
	}

	// The human-readable form must appear instead.
	if !strings.Contains(bodyAll, `<option value="meeting_notes_template">Meeting notes</option>`) {
		t.Error("_template type should show \"Meeting notes\", not a raw identifier\n" + truncate(bodyAll))
	}
}
