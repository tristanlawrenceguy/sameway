package api_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/server/servertest"
)

// The where parameter on API list endpoints filters by comparison operators,
// not just equality: >=, <=, >, < all narrow results as the query grammar
// documents. Each operator is tested with a different field to keep cases
// independent and readable.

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
