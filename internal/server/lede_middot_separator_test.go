package server_test

// On task and note detail pages, metadata elements in the lede must be
// separated by a middot (" · ") so screen readers announce them as distinct
// pieces of information instead of one concatenated string (backlog 1518).

import (
	"net/http"
	"strings"
	"testing"
)

// TestTaskDetailPersonAndAddedHaveMiddotSeparator asserts that a task detail
// page with a person reference separates the person chip and the "Added"
// timestamp with a middot (" · ") rather than a plain space. A plain space
// causes screen readers to concatenate them into one text node (e.g., "For
// Professor Chen Added") instead of announcing two distinct pieces of info.
// (Acceptance 1.)
func TestTaskDetailPersonAndAddedHaveMiddotSeparator(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var per struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{"name": "Professor Chen"}), &per)

	var task struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
		"title": "Call professor about CS301 assignment extension",
		"for":   per.ID,
	}), &task)

	// The lede must contain the person span and the whenMade span separated by a middot.
	lede := ledeHTML(t, h, "/t/task/"+task.ID)

	if !strings.Contains(lede, `class="sw-person"`) {
		t.Fatalf("lede should contain person chip:\n%s", lede)
	}

	if !strings.Contains(lede, `class="sw-detail__when`) {
		t.Fatalf("lede should contain whenMade span:\n%s", lede)
	}

	// The separator between the person span closing tag and the whenMade span
	// must be a middot (" · "), not just a plain space. With only a plain space,
	// screen readers concatenate the text nodes into one string.
	if strings.Contains(lede, `</span> </span class="sw-detail__when`) {
		t.Error("metadata elements are separated by a plain space instead of a middot; screen readers will concatenate them (e.g., \"For Professor Chen Added\")")
	}

	// The middot separator should be present between the person span and whenMade.
	if !strings.Contains(lede, `</span> · <span class="sw-detail__when`) {
		t.Errorf("lede should have a middot separator between the person chip and timestamp; got:\n%s", lede)
	}
}

// TestNoteDetailPinnedAndAddedHaveMiddotSeparator asserts that a note detail
// page with pinned state separates the mark (pinned checkbox) from the "Added"
// timestamp with a middot (" · ") rather than a plain space. Without it, screen
// readers announce "Pinned Added" as one concatenated string.
// (Acceptance 2.)
func TestNoteDetailPinnedAndAddedHaveMiddotSeparator(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var note struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title":  "Meeting notes",
		"pinned": true,
	}), &note)

	rec := get(t, h, "/t/note/"+note.ID)
	wantStatus(t, rec, http.StatusOK)
	body := rec.Body.String()

	lede := ledeHTML(t, h, "/t/note/"+note.ID)

	if !strings.Contains(lede, `class="sw-detail__when`) {
		t.Fatalf("lede should contain whenMade span:\n%s", lede)
	}

	// The separator between the form/mark and the whenMade span must be a middot.
	// A plain space causes concatenation: "Pinned Added" as one text node.
	if strings.Contains(lede, `</form> <span class="sw-detail__when`) {
		t.Error("mark and timestamp are separated by a plain space instead of a middot; screen readers will concatenate them (e.g., \"Pinned Added\")")
	}

	if !strings.Contains(lede, `</form> · <span class="sw-detail__when`) {
		t.Errorf("lede should have a middot separator between the mark and timestamp; got:\n%s", lede)
	}

	// Also verify the body contains the page (debug).
	if strings.Contains(body, `<div class="sw-lede">`) {
		// Good — the lede exists.
	} else {
		t.Error("page should contain a lede div")
	}
}
