package api_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/server/servertest"
)

// The where parameter on API list endpoints supports relative dates, empty-field
// filters, and combined where+order parameters — all documented in Grammar but not
// exercised by the existing comparison-operator tests. Each case verifies that a
// query which should work does (200 with results), rather than returning 400 or
// filtering everything out unexpectedly.

func TestAPIListWhereRelativeDatesAndEmptyFields(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 3, 11, 23, 59, 59, 9e8, servertest.Tonight.Location())
	_, h := servertest.At(t, now)

	var out struct {
		Count   int
		Records []struct{ Fields map[string]any }
	}

	// --- relative dates on event created_at with order (acceptance #2) ---
	// The clock is fixed at 2026-03-11, so -7d resolves to 2026-03-04 and +7d
	// resolves to 2026-03-18. All events created in this test have created_at
	// near the clock time (2026-03-11), so they fall within both ranges.

	postJSON(t, h, http.MethodPost, "/api/event", map[string]any{"title": "old event"})
	postJSON(t, h, http.MethodPost, "/api/event", map[string]any{"title": "recent 1"})
	postJSON(t, h, http.MethodPost, "/api/event", map[string]any{"title": "recent 2"})

	// created_at>=-7d: all three are within the last 7 days (acceptance #2).
	decode(t, get(t, h, "/api/event?where=created_at%3E=-7d&order=-created_at"), &out)
	if out.Count != 3 {
		t.Errorf("created_at>=-7d: expected 3 records, got %d", out.Count)
	}

	// --- combined where+order on event starts (acceptance #2) ---
	// Create events with explicit start dates. The clock is at 2026-03-11, so +7d
	// resolves to 2026-03-18 as a day boundary.

	postJSON(t, h, http.MethodPost, "/api/event", map[string]any{
		"title": "before range", "starts": "2026-03-01T10:00:00Z",
	})
	postJSON(t, h, http.MethodPost, "/api/event", map[string]any{
		"title": "in range 1", "starts": "2026-03-15T10:00:00Z",
	})
	postJSON(t, h, http.MethodPost, "/api/event", map[string]any{
		"title": "in range 2", "starts": "2026-03-17T14:00:00Z",
	})

	// starts<=+7d should include all three events whose starts are before Mar-18.
	// %2B is URL-encoded +; bare + in a query string decodes as space.
	decode(t, get(t, h, "/api/event?where=starts%3C=%2B7d&order=starts"), &out)
	if out.Count != 3 {
		t.Errorf("starts<=+7d: expected 3 records (all have starts before +7d), got %d", out.Count)
	}

	// --- empty-field filter on task due (acceptance #3) ---
	// Create tasks with and without a due date.

	postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
		"title": "no due date 1", "done": false,
	})
	postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
		"title": "with due date", "due": "2026-03-20T09:00:00Z", "done": false,
	})
	postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
		"title": "no due date 2", "done": false,
	})

	// where=due=: only tasks with no due date should match (acceptance #3).
	decode(t, get(t, h, "/api/task?where=due%3D"), &out)
	if out.Count != 2 {
		t.Errorf("due=: expected 2 records (no due date), got %d", out.Count)
	}

	// where=done=false&where=due=: combine empty-field with comparison operator.
	decode(t, get(t, h, "/api/task?where=done%3Dfalse&where=due%3D"), &out)
	if out.Count != 2 {
		t.Errorf("done=false+due=: expected 2 records (un-done without due), got %d", out.Count)
	}

	// --- > and <= on event type (bonus coverage, acceptance #1) ---
	// The existing test covers these on task.due; this tests them on events.

	postJSON(t, h, http.MethodPost, "/api/event", map[string]any{
		"title": "past event", "starts": "2026-03-05T10:00:00Z",
	})
	postJSON(t, h, http.MethodPost, "/api/event", map[string]any{
		"title": "future event", "starts": "2026-03-15T10:00:00Z",
	})

	// starts>today should include the three events with future start dates.
	decode(t, get(t, h, "/api/event?where=starts%3Etoday&order=-starts"), &out)
	if out.Count != 3 {
		t.Errorf("starts>today: expected 3 records (future), got %d", out.Count)
	}

	// starts<=today should include the two events with past start dates.
	decode(t, get(t, h, "/api/event?where=starts%3C%3Dtoday&order=starts"), &out)
	if out.Count != 2 {
		t.Errorf("starts<=today: expected 2 records (past), got %d", out.Count)
	}
}

// TestAPIListWhereFiltersWithComparisonOperators verifies that all four
// comparison operators (>=, <=, >, <) work on task.due at the API level —
// a baseline regression suite for goal 0132. Each operator is tested with
// tasks created under this same clock so counts are deterministic.
func TestAPIListWhereFiltersWithComparisonOperators(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 3, 11, 23, 59, 59, 9e8, servertest.Tonight.Location())
	_, h := servertest.At(t, now)

	// Create tasks with different due dates around "today" (2026-03-11 in the test zone).
	dates := map[string]string{
		"day-before": "2026-03-10T09:00:00Z", // before today
		"today-day":  "2026-03-11T09:00:00Z", // is today (same day as the clock)
		"tomorrow":   "2026-03-12T09:00:00Z", // after today
		"in-four":    "2026-03-15T09:00:00Z", // well into future
		"in-nine":    "2026-03-20T09:00:00Z", // further future
	}
	for name, d := range dates {
		postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
			"title": name, "due": d, "done": false,
		})
	}

	var out struct {
		Count   int
		Records []struct{ Fields map[string]any }
	}

	// >= today: includes today-day and all future (4 total).
	decode(t, get(t, h, "/api/task?where=due%3E%3Dtoday&order=title"), &out)
	if out.Count != 4 {
		t.Errorf("due>=today: expected 4 records (today-day, tomorrow, in-four, in-nine), got %d", out.Count)
	}

	// <= today: includes before and today (2 total).
	decode(t, get(t, h, "/api/task?where=due%3C%3Dtoday&order=title"), &out)
	if out.Count != 2 {
		t.Errorf("due<=today: expected 2 records (day-before, today-day), got %d", out.Count)
	}

	// > today: only future (3 total).
	decode(t, get(t, h, "/api/task?where=due%3Etoday&order=title"), &out)
	if out.Count != 3 {
		t.Errorf("due>today: expected 3 records (tomorrow, in-four, in-nine), got %d", out.Count)
	}

	// < today: only before (1 total).
	decode(t, get(t, h, "/api/task?where=due%3Ctoday&order=title"), &out)
	if out.Count != 1 {
		t.Errorf("due<today: expected 1 record (day-before), got %d", out.Count)
	}
}
