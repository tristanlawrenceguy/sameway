package server_test

// On the notes listing page, metadata pieces that sit side by side in a row —
// badges for status or pinned state, and the "Added <time>" timestamp — must be
// separated with middot (" · ") so screen readers announce each piece distinctly.
// This covers acceptance items 1–3 of task 0445 (backlog 1518).

import (
	"net/http"
	"strings"
	"testing"
)

// TestNoteListRowSeparatesPublishedAndPinnedWithMiddot verifies that a note row
// showing both "Published" and "Pinned" badges has middot (" · ") separators
// between them, not just spaces. (Acceptance 1.)
func TestNoteListRowSeparatesPublishedAndPinnedWithMiddot(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title":  "Pinned published note for separator check",
		"pinned": true,
		"status": "published",
	}), &rec)

	body := get(t, h, "/t/note").Body.String()

	rowStart := strings.Index(body, `href="/t/note/`+rec.ID)
	if rowStart < 0 {
		t.Fatalf("could not find note row in page")
	}
	rowEnd := strings.Index(body[rowStart:], "</li>")
	if rowEnd < 0 {
		t.Fatalf("could not find end of note row")
	}
	row := body[rowStart : rowStart+rowEnd]

	// Both badges must be present.
	if !strings.Contains(row, ">Published</span>") {
		t.Errorf("note list row must show Published badge; found in:\n%s", truncate(row))
	}
	if !strings.Contains(row, ">Pinned</span>") {
		t.Errorf("note list row must show Pinned badge; found in:\n%s", truncate(row))
	}

	// The two badges must be separated by a middot, not just a space.
	if strings.Contains(row, ">Published</span> · <span") &&
		strings.Contains(row, ">Pinned</span> · <span") {
		return
	}

	t.Errorf("note list row metadata pieces must use middot separators; "+
		"expected 'Published</span> · <span ... Pinned</span> · <span'; "+
		"found: %s", truncate(row))
}

// TestNoteListRowSeparatesBadgeAndAddedWithMiddot verifies that a note row with
// a status badge and the "Added" timestamp has a middot separator between them,
// not just a space. (Acceptance 1.)
func TestNoteListRowSeparatesBadgeAndAddedWithMiddot(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title":  "Published note for badge-to-added separator check",
		"status": "published",
	}), &rec)

	body := get(t, h, "/t/note").Body.String()

	rowStart := strings.Index(body, `href="/t/note/`+rec.ID)
	if rowStart < 0 {
		t.Fatalf("could not find note row in page")
	}
	rowEnd := strings.Index(body[rowStart:], "</li>")
	if rowEnd < 0 {
		t.Fatalf("could not find end of note row")
	}
	row := body[rowStart : rowStart+rowEnd]

	// The Published badge and the Added timestamp must both be present.
	if !strings.Contains(row, ">Published</span>") {
		t.Errorf("note list row must show Published badge; found in:\n%s", truncate(row))
	}
	if !strings.Contains(row, `<span class="sw-muted">Added`) {
		t.Errorf("note list row must show Added timestamp; found in:\n%s", truncate(row))
	}

	// They must be separated by a middot.
	if strings.Contains(row, ">Published</span> · <span class=\"sw-muted\">Added") {
		return
	}

	t.Errorf("note list row must separate badge and Added timestamp with middot; "+
		"expected 'Published</span> · <span class=\"sw-muted\">Added'; "+
		"found: %s", truncate(row))
}

// TestNoteListRowHasNoConcatenatedMetadata verifies that no note list row has
// adjacent metadata pieces joined with only a space — specifically that "Pinned"
// and "Added" never appear as one concatenated string in the accessibility tree.
// (Acceptance 2.)
func TestNoteListRowHasNoConcatenatedMetadata(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title":  "Pinned note for concatenated metadata check",
		"pinned": true,
	}), &rec)

	body := get(t, h, "/t/note").Body.String()

	rowStart := strings.Index(body, `href="/t/note/`+rec.ID)
	if rowStart < 0 {
		t.Fatalf("could not find note row in page")
	}
	rowEnd := strings.Index(body[rowStart:], "</li>")
	if rowEnd < 0 {
		t.Fatalf("could not find end of note row")
	}
	row := body[rowStart : rowStart+rowEnd]

	// The Pinned badge and Added timestamp must both be present.
	if !strings.Contains(row, ">Pinned</span>") {
		t.Errorf("note list row must show Pinned badge; found in:\n%s", truncate(row))
	}
	if !strings.Contains(row, `<span class="sw-muted">Added`) {
		t.Errorf("note list row must show Added timestamp; found in:\n%s", truncate(row))
	}

	// Between the closing Pinned span and the "Added" text there must be a middot.
	// Without it the browser accessibility tree concatenates them into one text node:
	// "Pinned Added" — which screen readers announce as an unbroken phrase.
	if strings.Contains(row, ">Pinned</span> · <span class=\"sw-muted\">Added") {
		return
	}

	t.Errorf("note list row must separate Pinned badge and Added timestamp with "+
		"middot; expected 'Pinned</span> · <span ... Added'; "+
		"found: %s", truncate(row))
}
