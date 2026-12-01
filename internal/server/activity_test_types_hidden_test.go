package server_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// Test types created via add_type must not appear as options in the What
// filter dropdown on /activity, while real content types and URL-parameter
// filtering continue to work. Covers acceptance items 1–3.

func TestActivityFilterDropdownHidesTestTypes(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Register a workspace test type via the API (the way an agent does).
	rec := postJSON(t, h, http.MethodPost, "/api/tools/add_type", map[string]any{
		"name": "test_adhoc", "description": "A test.", "properties": []map[string]any{
			{"name": "title", "kind": "string"},
		},
	})
	if rec.Code >= 300 {
		t.Fatalf("add_type failed: %d %s", rec.Code, truncate(rec.Body.String()))
	}

	// Register a second test type so we check two names.
	postJSON(t, h, http.MethodPost, "/api/tools/add_type", map[string]any{
		"name": "test_agents", "description": "Another test.", "properties": []map[string]any{
			{"name": "title", "kind": "string"},
		},
	})

	// Seed activity entries for the test type so it shows up in the log.
	records.Record(a.Store, "human", records.Change{Action: "created", Component: "test_adhoc", ID: "ta1", Detail: "One"})
	records.Record(a.Store, "human", records.Change{Action: "created", Component: "task", ID: "t1", Detail: "A real task"})

	body := get(t, h, "/activity").Body.String()

	// Test type labels must NOT appear as dropdown options.
	for _, bad := range []string{"Test Adhocs", "Test Agents"} {
		if strings.Contains(body, ">"+bad+"</option>") {
			t.Errorf("What filter must not show %q\n%s", bad, truncate(body))
		}
	}

	wantStatus(t, get(t, h, "/activity"), http.StatusOK)
}

func TestRealContentTypesStillInWhatFilter(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Register a test type (so the filter is active).
	postJSON(t, h, http.MethodPost, "/api/tools/add_type", map[string]any{
		"name": "test_types", "description": "Test.", "properties": []map[string]any{
			{"name": "title", "kind": "string"},
		},
	})

	// Seed entries for real types and the test type.
	records.Record(a.Store, "human", records.Change{Action: "created", Component: "task", ID: "t1", Detail: "Dig"})
	records.Record(a.Store, "human", records.Change{Action: "added", Component: "note", ID: "n1", Detail: "Note"})
	records.Record(a.Store, "assistant", records.Change{Action: "added", Component: "reminder", ID: "r1", Detail: "Remind"})
	records.Record(a.Store, "human", records.Change{Action: "created", Component: "test_types", ID: "tt1", Detail: "X"})

	body := get(t, h, "/activity").Body.String()

	for _, want := range []string{
		`<option value="task">Tasks</option>`,
		`<option value="note">Notes</option>`,
		`<option value="reminder">Reminders</option>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("real type %q should appear in What filter\n%s", want, truncate(body))
		}
	}

	// The test_types option must be absent.
	if strings.Contains(body, ">Test Types</option>") || strings.Contains(body, `>test_types</option>`) {
		t.Errorf("test type must not appear as a What filter option\n%s", truncate(body))
	}
}

func TestActivityKindParamStillWorksForTestTypes(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Register the test type.
	postJSON(t, h, http.MethodPost, "/api/tools/add_type", map[string]any{
		"name": "test_adhoc", "description": "Test.", "properties": []map[string]any{
			{"name": "title", "kind": "string"},
		},
	})

	// Seed one entry of each real and test type.
	records.Record(a.Store, "human", records.Change{Action: "created", Component: "task", ID: "t1", Detail: "Task"})
	records.Record(a.Store, "human", records.Change{Action: "created", Component: "test_adhoc", ID: "ta1", Detail: "Adhoc"})

	// Filtering by ?kind=test_adhoc should still work (entry appears).
	body := get(t, h, "/activity?kind=test_adhoc").Body.String()
	if !strings.Contains(body, "Adhoc") {
		t.Errorf("?kind=test_adhoc should show the test type entry\n%s", truncate(body))
	}

	// The option must still be absent from dropdown.
	bodyAll := get(t, h, "/activity").Body.String()
	if strings.Contains(bodyAll, ">Test adhocs</option>") {
		t.Errorf("test_adhoc option must not appear in What filter\n%s", truncate(bodyAll))
	}

	wantStatus(t, get(t, h, "/activity?kind=test_adhoc"), http.StatusOK)
}
