package server_test

import (
	"strings"
	"testing"
)

// TestHabitDetailReminderTimeShowsPlainEnglish asserts that a habit with a
// 24-hour reminder time displays it as plain English on its detail page.
// Covers acceptance items 1–3: "21:00" → "9pm", "08:30" → "8:30am",
// "12:00" → "midday".
func TestHabitDetailReminderTimeShowsPlainEnglish(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input string
		want  string
	}{
		{"21:00", "9pm"},
		{"08:30", "8:30am"},
		{"12:00", "midday"},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			a, h := newApp(t)

			rec, err := a.Store.Create("habit", map[string]any{
				"name":   "Test Habit",
				"target": 1.0,
				"unit":   "",
				"remind": tc.input,
			})
			if err != nil {
				t.Fatal(err)
			}

			page := get(t, h, "/t/habit/"+rec.ID).Body.String()

			// The Remind at label must appear in the definition list.
			if !strings.Contains(page, "Remind at") {
				t.Errorf("habit detail page should show \"Remind at\" label; got:\n%s", truncate(page))
			}

			// The formatted plain English time must appear in the page body.
			if !strings.Contains(page, tc.want) {
				t.Errorf("habit detail page should show %q for remind=%q;\ngot:\n%s", tc.want, tc.input, truncate(page))
			}

			// The raw 24-hour value must not appear as the display value.
			if strings.Contains(page, ">"+tc.input) {
				t.Errorf("habit detail page should not show raw %q; got:\n%s", tc.input, truncate(page))
			}
		})
	}
}
