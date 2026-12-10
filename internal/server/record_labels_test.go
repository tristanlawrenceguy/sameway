package server_test

// TestRecordPageLabels verifies that record pages render human-readable type
// labels, plain-language date/time formats (plain-time rendering), and
// schema-defined field labels instead of raw technical names across all major
// types. This is the final condition of goal 0148: a single integration test
// asserting the work done by tasks 0395 (habit reminder times), 0396 (file
// metadata labels), and earlier label fixes.

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/server"
)

// TestRecordPageLabels runs subtests for each major record type, asserting that
// detail pages show human-readable labels and task lists use ordinal
// disambiguation. (Acceptance 1.)
func TestRecordPageLabels(t *testing.T) {
	t.Parallel()

	t.Run("HabitDetailShowsPlainTimeAndLabel", func(t *testing.T) {
		t.Parallel()
		a, h := newApp(t)

		rec, err := a.Store.Create(server.HabitType, map[string]any{
			"name":   "Take medicine",
			"target": 1.0,
			"unit":   "",
			"remind": "21:00",
		})
		if err != nil {
			t.Fatal(err)
		}

		page := get(t, h, "/t/habit/"+rec.ID).Body.String()

		// The plain English time must appear. (Acceptance 2.)
		if !strings.Contains(page, "9pm") {
			t.Errorf("habit detail should show \"9pm\" for remind=21:00;\n%s", truncate(page))
		}

		// The raw 24-hour value must not appear as display text. (Acceptance 2.)
		if strings.Contains(page, ">21:00") {
			t.Errorf("habit detail should not show raw \"21:00\";\n%s", truncate(page))
		}

		// The schema label "Remind at" must appear, not the field name "remind". (Acceptance 1.)
		if !strings.Contains(page, "Remind at") {
			t.Errorf("habit detail should show \"Remind at\" label;\n%s", truncate(page))
		}
	})

	t.Run("FileDetailShowsSchemaLabelsNotFieldNames", func(t *testing.T) {
		t.Parallel()
		a, h := newApp(t)

		file, err := a.Store.Create(server.FileType, map[string]any{
			"title":  "Song One",
			"name":   "song.flac",
			"kind":   "music",
			"size":   5000000,
			"path":   "abc123def456",
			"track":  3,
			"disc":   2,
			"skip":   40,
			"status": "ready",
		})
		if err != nil {
			t.Fatal(err)
		}

		page := get(t, h, "/t/file/"+file.ID).Body.String()

		// Schema-defined labels must appear as <dt> terms. (Acceptance 1 & 3.)
		for _, want := range []string{`<dt>Track</dt>`, `<dt>Disc</dt>`, `<dt>Skip intro</dt>`} {
			if !strings.Contains(page, want) {
				t.Errorf("file detail should show readable label %s;\n%s", want, truncate(page))
			}
		}

		// Raw technical names must NOT appear as <dt> terms. (Acceptance 3.)
		for _, bad := range []string{`<dt>track</dt>`, `<dt>disc</dt>`, `<dt>skip</dt>`} {
			if strings.Contains(page, bad) {
				t.Errorf("file detail should not show raw field name %s;\n%s", bad, truncate(page))
			}
		}

		// The data-label attributes must carry schema labels. (Acceptance 3.)
		for _, want := range []string{`data-label="Track"`, `data-label="Disc"`, `data-label="Skip intro"`} {
			if !strings.Contains(page, want) {
				t.Errorf("file detail should have %s on the definition;\n%s", want, truncate(page))
			}
		}
	})

	t.Run("NoteDetailShowsHumanReadableLabels", func(t *testing.T) {
		t.Parallel()
		a, h := newApp(t)

		rec, err := a.Store.Create("note", map[string]any{
			"title":  "Meeting notes",
			"body":   "Discussed the project timeline.",
			"status": "draft",
		})
		if err != nil {
			t.Fatal(err)
		}

		page := get(t, h, "/t/note/"+rec.ID).Body.String()

		// Schema-defined labels must appear. (Acceptance 1.)
		if !strings.Contains(page, "Title") {
			t.Errorf("note detail should show \"Title\" label;\n%s", truncate(page))
		}

		// Raw technical field names must NOT appear as visible <dt> terms. (Acceptance 1.)
		for _, bad := range []string{`<dt>title</dt>`, `<dt>body</dt>`, `<dt>status</dt>`} {
			if strings.Contains(page, bad) {
				t.Errorf("note detail should not show raw field name %s as a label;\n%s", bad, truncate(page))
			}
		}

		// No "Created" or other machine words should appear as labels. (Acceptance 1.)
		if strings.Contains(page, `<dt>Created</dt>`) {
			t.Errorf("note detail should not show \"Created\" label;\n%s", truncate(page))
		}
	})

	t.Run("TaskListUsesOrdinalDisambiguationNotTimestamps", func(t *testing.T) {
		t.Parallel()
		_, h := newApp(t)

		for range 2 {
			wantStatus(t, postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
				"title": "Call plumber",
				"due":   "2026-10-05",
			}), http.StatusCreated)
		}

		page := get(t, h, "/t/task").Body.String()

		// Ordinal labels must appear for duplicates. (Acceptance 4.)
		if !strings.Contains(page, "Call plumber") {
			t.Fatal("task list should show the task title\n" + truncate(page))
		}
		if !strings.Contains(page, "(second of 2)") && !strings.Contains(page, "(first of 2)") {
			t.Errorf("duplicate tasks on /t/task should use ordinal labels like (first of 2) or (second of 2);\n%s", truncate(page))
		}

		// Raw timestamp suffixes must NOT appear in link accessible names. (Acceptance 4.)
		if strings.Contains(page, "(added ") {
			t.Errorf("task list should not show raw timestamp suffix like \"(added …)\";\n%s", truncate(page))
		}
	})

}
