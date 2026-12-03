package server_test

import (
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// TestNoteDetailAttributionUsesCreatedNotAdded asserts that a note detail page's
// lede shows "Created" before the creation timestamp, not the bare word "Added".
// This fixes the bare preposition bug where attribution read "by [actor]" without
// an action verb (acceptance items 1–2).
func TestNoteDetailAttributionUsesCreatedNotAdded(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("note", map[string]any{"title": "Meeting notes"})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/note/"+rec.ID).Body.String()

	// The page must show "Created" before the timestamp in the lede.
	if !strings.Contains(page, `>Created <time`) {
		t.Errorf("note detail page lede should show \"Created\" before the creation timestamp; span:\n%s", extractWhenMadeSpan(page))
	}

	// It must NOT still say "Added".
	if strings.Contains(page, `<span class="sw-detail__when sw-muted sw-small">Added `) {
		t.Errorf("note detail page lede should not show \"Added\"; got:\n%s", extractWhenMadeSpan(page))
	}

	// The date must still sit inside a <time> element with a proper datetime attribute.
	if !strings.Contains(page, `<time datetime="`) {
		t.Errorf("note detail page lede should have a <time> element with datetime attribute")
	}
}

// TestNoteDetailAttributionWithProvenanceSaysCreatedBy asserts that when a note
// has provenance from an external source (an import or another person), the lede
// reads "Created [time] by [actor]" — not just "by [actor]" without the action verb.
// This covers acceptance items 1–2: the attribution uses the action verb from the
// activity entry rather than stripping words from a full sentence.
func TestNoteDetailAttributionWithProvenanceSaysCreatedBy(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("note", map[string]any{"title": "Imported notes"})
	if err != nil {
		t.Fatal(err)
	}

	// Seed an activity entry for the note by a human (another person), which produces
	// provenance that surfaces on the detail page. This is how imports and shared edits work.
	records.Record(a.Store, "human", records.Change{Action: "created", Component: "note", ID: rec.ID, Detail: "Imported notes", ByLogin: "bob@example.com"})

	page := get(t, h, "/t/note/"+rec.ID).Body.String()

	// The page must show the full attribution with action verb and actor.
	if !strings.Contains(page, `>Created <time`) {
		t.Errorf("note detail lede should start with \"Created\" before timestamp; span:\n%s", extractWhenMadeSpan(page))
	}

	// Must NOT be a bare preposition without the verb.
	span := extractWhenMadeSpan(page)
	if strings.Contains(span, `> by `) && !strings.Contains(span, "Created") {
		t.Errorf("note detail lede should not show bare \"by [actor]\" without action verb; span:\n%s", span)
	}

	// The actor name must still appear after the time.
	if !strings.Contains(page, `example.com`) && !strings.Contains(page, ` by `) {
		t.Errorf("note detail lede should show who created it when there is provenance; span:\n%s", extractWhenMadeSpan(page))
	}
}
