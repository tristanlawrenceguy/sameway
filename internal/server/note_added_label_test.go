package server_test

import (
	"strings"
	"testing"
)

// TestNoteDetailLedeShowsAddedLabel asserts that a note detail page's lede
// shows "Added" before the creation timestamp (acceptance item 2).
func TestNoteDetailLedeShowsAddedLabel(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("note", map[string]any{"title": "Meeting notes"})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/note/"+rec.ID).Body.String()

	// The page must show "Added" before the timestamp in the lede.
	if !strings.Contains(page, `>Added <time`) {
		t.Errorf("note detail page lede should show \"Added\" before the creation timestamp; span:\n%s", extractWhenMadeSpan(page))
	}

	// The date must still sit inside a <time> element with a proper datetime attribute.
	if !strings.Contains(page, `<time datetime="`) {
		t.Errorf("note detail page lede should have a <time> element with datetime attribute")
	}
}
