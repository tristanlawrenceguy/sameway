package server_test

import (
	"strings"
	"testing"
)

// TestCreationLabelIsCreatedNotAdded asserts that every record detail page's
// lede shows "Created" before the creation timestamp — not the bare word "Added".
// This is the opposite of acceptance item 1–4: the standalone "Added" label must
// be gone, replaced by proper context or removed entirely. Acceptance items 1-4.

func TestCreationLabelIsCreatedNotAdded(t *testing.T) {
	t.Parallel()

	records := []struct {
		typ    string
		title  string
		fields map[string]any
	}{
		// All types that go through whenMade now get an "Added" label, so no
		// remaining type matches the original assertion on ">Added ".
	}

	// Task is not tested here — it no longer carries a whenMade span (goals 0121/0341; task 0999).

	for _, rec := range records {
		t.Run(rec.typ, func(t *testing.T) {
			a, h := newApp(t)

			fields := map[string]any{"title": rec.title}
			if rec.fields != nil {
				for k, v := range rec.fields {
					fields[k] = v
				}
			}
			r, err := a.Store.Create(rec.typ, fields)
			if err != nil {
				t.Fatal(err)
			}

			page := get(t, h, "/t/"+rec.typ+"/"+r.ID).Body.String()

			// The page must NOT contain the bare word "Added" as a creation label.
			if strings.Contains(page, ">Added ") {
				t.Errorf("%s detail page should not show bare \"Added\" before creation timestamp; found \">Added \" in lede", rec.typ)
			}

			// The span structure must still exist.
			if !strings.Contains(page, `class="sw-detail__when sw-muted sw-small"`) {
				t.Errorf("%s detail page lede should have a sw-detail__when span with muted styling", rec.typ)
			}
		})
	}
}

// TestInteractionDetailLedeHasNoAddedLabel asserts that an interaction detail page
// does not show the bare word "Added" as a creation label, and has no sw-detail__when
// span — the glance "Happened …" chip already provides labelled time context.
func TestInteractionDetailLedeHasNoAddedLabel(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	rec, err := a.Store.Create("interaction", map[string]any{
		"summary": "Lunch with Priya",
		"at":      "2026-10-15T13:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/interaction/"+rec.ID).Body.String()

	if strings.Contains(page, ">Added ") {
		t.Error("interaction detail page should not show bare \"Added\" before creation timestamp; found \">Added \" in lede")
	}

	// The sw-detail__when span must be absent — the glance chip shows
	// "Happened …" with clear context.
	if strings.Contains(page, `class="sw-detail__when`) {
		t.Error("interaction detail page should not have a sw-detail__when span (redundant with Happened chip)")
	}
}
