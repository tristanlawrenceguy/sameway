package agenda_test

import (
	"net/http"
	"strings"
	"testing"
)

// Overdue tasks in Weekly Review receive a visual-distinction class and
// screen-reader label; the CSS rules for that class exist.
func TestOverdueTasksInReviewAreStyledDistinctly(t *testing.T) {
	t.Parallel()
	a, h := newAppAt(t, tonight)
	now := tonight
	day := func(d int) string { return now.AddDate(0, 0, d).Format("2006-01-02") }

	// Create tasks: one done this week, two overdue, one due this week.
	for _, f := range []map[string]any{
		{"title": "Done task", "due": day(-1), "done": true},
		{"title": "Overdue first", "due": day(-3)},
		{"title": "Overdue second", "due": day(-2)},
		{"title": "Due this week", "due": day(2)},
	} {
		if _, err := a.Store.Create("task", f); err != nil {
			t.Fatal(err)
		}
	}

	page := get(t, h, "/review").Body.String()

	// Acceptance 1: overdue tasks are visually distinct — they carry the
	// sw-row--overdue class on their <li> element.
	if !strings.Contains(page, `class="sw-row--overdue"`) {
		t.Errorf("overdue rows should have sw-row--overdue class")
	}

	// The done task must NOT have that class.
	doneRowStart := strings.Index(page, "Done this week")
	if doneRowStart >= 0 {
		doneSection := page[doneRowStart:]
		doneEnd := strings.Index(doneSection, "<h2>")
		if doneEnd < 0 {
			doneEnd = len(doneSection)
		}
		if strings.Contains(doneSection[:doneEnd], `class="sw-row--overdue"`) {
			t.Error("done rows must not have sw-row--overdue class")
		}
	}

	// Acceptance 2: two visual cues — the CSS rules exist in the stylesheet.
	cssContent := readCSSFile(t, h)
	if !strings.Contains(cssContent, ".sw-row--overdue .sw-row__link") {
		t.Error("CSS must define .sw-row--overdue .sw-row__link (colour cue)")
	}
	if !strings.Contains(cssContent, "text-decoration: line-through") || !strings.Contains(cssContent, ".sw-row--overdue") {
		t.Error("CSS must use strikethrough as a second visual cue on overdue rows")
	}

	// Acceptance 3: screen-reader text — a visually-hidden label saying
	// "overdue" appears next to each overdue task title.
	if !strings.Contains(page, `class="sw-visually-hidden">, overdue</span>`) {
		t.Errorf("each overdue row should include a visually-hidden 'overdue' label for screen readers")
	}

	// The overdue label text must not appear on done or ahead rows.
	aheadStart := strings.Index(page, "The week ahead")
	if aheadStart >= 0 {
		aheadSection := page[aheadStart:]
		aheadEnd := len(aheadSection)
		if strings.Contains(aheadSection[:aheadEnd], `class="sw-visually-hidden">, overdue</span>`) {
			t.Error("ahead rows must not have the 'overdue' screen-reader label")
		}
	}

	// The CSS rules also exist in the stylesheet file on disk.
	if !strings.Contains(cssContent, `.sw-row--overdue .sw-row__link`) {
		t.Error("07-layout.css must contain .sw-row--overdue rules")
	}
}

func readCSSFile(t *testing.T, h http.Handler) string {
	t.Helper()
	resp := get(t, h, "/design/base/07-layout.css")
	return resp.Body.String()
}
