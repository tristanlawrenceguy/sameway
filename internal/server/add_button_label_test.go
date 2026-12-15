package server_test

// Add button always uses singular type key, not custom label.
// Task 0424: every list page's Add button must show "Add a <type>" regardless
// of any custom label set via POST /api/types/{name}. The visible text comes
// from the type's name (singular), never from t.Label or DisplayLabel.

import (
	"net/http"
	"strings"
	"testing"
)

// TestAddButtonShowsSingularTypeKeyNotCustomLabel sets a custom label on the
// note type via API and verifies the Add button still shows "Add a note" (the
// singular type key), not the custom label. Covers acceptance items 3, 7.
func TestAddButtonShowsSingularTypeKeyNotCustomLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	// Set a custom label on the note type via the API.
	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{
		"label": "Updated Label",
	})

	body := get(t, h, "/t/note").Body.String()

	// The Add button visible text must use the singular type key.
	if !strings.Contains(body, ">Add a note") {
		t.Errorf("add button should show 'Add a note' (singular type key), not custom label.\n\nPage body starts with:\n%s", truncate(body))
	}

	// The visible text must NOT contain the custom label.
	if strings.Contains(body, ">Updated Label</button>") {
		t.Errorf("add button must not show custom label 'Updated Label' in visible text.\n\nPage body starts with:\n%s", truncate(body))
	}

	// Must not have duplicate words (no visually-hidden span repeating the type).
	addBtn := `<button`
	idx := strings.Index(body, addBtn)
	if idx < 0 {
		t.Fatal("could not find Add button")
	}
	rest := body[idx:]
	btnEnd := strings.Index(rest, "</button>")
	if btnEnd < 0 {
		t.Fatal("could not find end of Add button")
	}
	btnContent := rest[:btnEnd]

	// Count occurrences of "note" in the button content (excluding "sw-visually-hidden").
	visHiddenStart := strings.Index(btnContent, `class="sw-visually-hidden">`)
	if visHiddenStart >= 0 {
		// Only count words before the visually hidden span.
		btnContent = btnContent[:visHiddenStart]
	}
	noteCount := strings.Count(strings.ToLower(btnContent), "note")
	if noteCount > 1 {
		t.Errorf("add button visible text contains duplicate 'note': %s\nButton content: %s", btnContent, btnContent)
	}
}

// The following tests verify that each of the six provided types shows its
// singular type key on the Add button, even when a custom label is set via API.
// Covers acceptance items 1-6.

func TestAddButtonTaskUsesSingular(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/task", map[string]any{
		"label": "Custom Tasks",
	})

	body := get(t, h, "/t/task").Body.String()

	if !strings.Contains(body, ">Add a task") {
		t.Errorf("add button for task should show 'Add a task', not custom label.\n\nPage body starts with:\n%s", truncate(body))
	}
	if strings.Contains(body, ">Custom Tasks</button>") || strings.Contains(body, ">Add Custom Tasks</button>") {
		t.Errorf("add button must not show custom label 'Custom Tasks' in visible text.\n\nPage body starts with:\n%s", truncate(body))
	}
}

func TestAddButtonEventUsesSingular(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/event", map[string]any{
		"label": "Custom Events",
	})

	body := get(t, h, "/t/event").Body.String()

	if !strings.Contains(body, ">Add an event") {
		t.Errorf("add button for event should show 'Add an event', not custom label.\n\nPage body starts with:\n%s", truncate(body))
	}
	if strings.Contains(body, ">Custom Events</button>") || strings.Contains(body, ">Add Custom Events</button>") {
		t.Errorf("add button must not show custom label 'Custom Events' in visible text.\n\nPage body starts with:\n%s", truncate(body))
	}
}

func TestAddButtonProjectUsesSingular(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/project", map[string]any{
		"label": "Custom Projects",
	})

	body := get(t, h, "/t/project").Body.String()

	if !strings.Contains(body, ">Add a project") {
		t.Errorf("add button for project should show 'Add a project', not custom label.\n\nPage body starts with:\n%s", truncate(body))
	}
	if strings.Contains(body, ">Custom Projects</button>") || strings.Contains(body, ">Add Custom Projects</button>") {
		t.Errorf("add button must not show custom label 'Custom Projects' in visible text.\n\nPage body starts with:\n%s", truncate(body))
	}
}

func TestAddButtonPersonUsesSingular(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/person", map[string]any{
		"label": "Custom People",
	})

	body := get(t, h, "/t/person").Body.String()

	if !strings.Contains(body, ">Add a person") {
		t.Errorf("add button for person should show 'Add a person', not custom label.\n\nPage body starts with:\n%s", truncate(body))
	}
	if strings.Contains(body, ">Custom People</button>") || strings.Contains(body, ">Add Custom People</button>") {
		t.Errorf("add button must not show custom label 'Custom People' in visible text.\n\nPage body starts with:\n%s", truncate(body))
	}
}

func TestAddButtonHabitUsesSingular(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types/habit", map[string]any{
		"label": "Custom Habits",
	})

	body := get(t, h, "/t/habit").Body.String()

	if !strings.Contains(body, ">Add a habit") {
		t.Errorf("add button for habit should show 'Add a habit', not custom label.\n\nPage body starts with:\n%s", truncate(body))
	}
	if strings.Contains(body, ">Custom Habits</button>") || strings.Contains(body, ">Add Custom Habits</button>") {
		t.Errorf("add button must not show custom label 'Custom Habits' in visible text.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// AddButtonForCustomMultiWordType shows "Add a <type>" for custom types
// whose names split into multiple words (underscores become spaces). Covers
// acceptance items 1–4: meeting_notes_template, sprint_retrospective,
// team_standup, my_medicine_schedule.
func TestAddButtonForCustomMultiWordType(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	// Create a custom type with an underscore name that becomes multiple words.
	postJSON(t, h, http.MethodPost, "/api/types", map[string]any{
		"name":        "meeting_notes_template",
		"description": "Template for meeting notes",
		"title":       "title",
		"fields": []map[string]any{
			{"name": "title", "type": "string"},
		},
	})

	body := get(t, h, "/t/meeting_notes_template").Body.String()

	if !strings.Contains(body, ">Add a meeting notes template") {
		t.Errorf("add button for custom multi-word type should show 'Add a meeting notes template', not missing article.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// AddButtonForSprintRetrospective shows "Add a sprint retrospective". Covers
// acceptance item 2.
func TestAddButtonForSprintRetrospective(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types", map[string]any{
		"name":        "sprint_retrospective",
		"description": "Sprint retrospective",
		"title":       "title",
		"fields": []map[string]any{
			{"name": "title", "type": "string"},
		},
	})

	body := get(t, h, "/t/sprint_retrospective").Body.String()

	if !strings.Contains(body, ">Add a sprint retrospective") {
		t.Errorf("add button should show 'Add a sprint retrospective', not missing article.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// AddButtonForTeamStandup shows "Add a team standup". Covers acceptance item 3.
func TestAddButtonForTeamStandup(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types", map[string]any{
		"name":        "team_standup",
		"description": "Team standup",
		"title":       "title",
		"fields": []map[string]any{
			{"name": "title", "type": "string"},
		},
	})

	body := get(t, h, "/t/team_standup").Body.String()

	if !strings.Contains(body, ">Add a team standup") {
		t.Errorf("add button should show 'Add a team standup', not missing article.\n\nPage body starts with:\n%s", truncate(body))
	}
}

// AddButtonForMyMedicineSchedule shows "Add a my medicine schedule" (grammatically
// awkward due to the "my_" prefix, but consistently has an article). Covers
// acceptance item 4.
func TestAddButtonForMyMedicineSchedule(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	postJSON(t, h, http.MethodPost, "/api/types", map[string]any{
		"name":        "my_medicine_schedule",
		"description": "Medicine schedule",
		"title":       "title",
		"fields": []map[string]any{
			{"name": "title", "type": "string"},
		},
	})

	body := get(t, h, "/t/my_medicine_schedule").Body.String()

	if !strings.Contains(body, ">Add a my medicine schedule") {
		t.Errorf("add button should show 'Add a my medicine schedule' (article present despite awkward grammar).\n\nPage body starts with:\n%s", truncate(body))
	}
}
