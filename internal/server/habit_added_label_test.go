package server_test

import (
	"strings"
	"testing"
)

// TestHabitDetailLedeShowsAddedLabel asserts that a habit detail page's lede
// shows "Added" before the creation timestamp (acceptance item 1).
func TestHabitDetailLedeShowsAddedLabel(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("habit", map[string]any{
		"name":   "Water",
		"target": 8.0,
		"unit":   "glasses",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/habit/"+rec.ID).Body.String()

	// The page must show "Added" before the timestamp in the lede.
	if !strings.Contains(page, `>Added <time`) {
		t.Errorf("habit detail page lede should show \"Added\" before the creation timestamp; span:\n%s", extractWhenMadeSpan(page))
	}

	// The date must still sit inside a <time> element with a proper datetime attribute.
	if !strings.Contains(page, `<time datetime="`) {
		t.Errorf("habit detail page lede should have a <time> element with datetime attribute")
	}
}
