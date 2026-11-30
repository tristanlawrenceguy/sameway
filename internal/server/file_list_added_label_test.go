package server_test

// File list rows show an "Added" label before their timestamp, matching how
// Person rows work. Acceptance item 1 of task 0348 (backlog 1078).

import (
	"net/http"
	"strings"
	"testing"
)

// TestFileListRowShowsAddedLabel verifies that a file row on /t/file shows an
// "Added" label before its time element, so screen readers announce "Added
// today at …am/pm" instead of a bare relative date. (Acceptance 1.)
func TestFileListRowShowsAddedLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/file", map[string]any{
		"title": "Test file for added label",
	}), &rec)

	body := get(t, h, "/t/file").Body.String()

	rowStart := strings.Index(body, `href="/t/file/`+rec.ID)
	if rowStart < 0 {
		t.Fatalf("could not find file row in page\n%s", truncate(body))
	}
	rowEnd := strings.Index(body[rowStart:], "</li>")
	if rowEnd < 0 {
		t.Fatalf("could not find end of file row\n%s", truncate(body))
	}
	row := body[rowStart : rowStart+rowEnd]

	// The row must contain "Added" immediately before a time element.
	if !strings.Contains(row, "Added <time") && !strings.Contains(row, "Added<time") {
		t.Errorf("file list row should show an 'Added' label before the date.\nRow HTML: %s", truncate(row))
	}

	// The time element must still be present (the date is not removed).
	if !strings.Contains(row, "<time ") {
		t.Errorf("file list row should still contain a <time> element with the date.\nRow HTML: %s", truncate(row))
	}
}
