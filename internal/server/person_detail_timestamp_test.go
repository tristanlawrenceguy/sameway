package server_test

// On a person detail page (e.g., /t/person/<id>) the lede must never show
// more than one date reference: the interaction summary ("last Sun 18 Oct") is
// enough, and for zero-interaction persons "Added <date>" replaces it. No bare
// unlabelled <time> element may follow either summary or "Added".

import (
	"net/http"
	"strings"
	"testing"
)

// TestPersonDetailWithInteractionsNoBareTimestamp asserts that a person detail
// page with interactions shows the interaction summary ("N interaction(s), last
// ...") and no separate bare <time> element follows it. The count badge already
// carries the date context, so a second time element would be duplicate and
// unlabelled for screen readers. Covers acceptance item 1.
func TestPersonDetailWithInteractionsNoBareTimestamp(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var person struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Interaction Detail Test",
	}), &person)

	postJSON(t, h, http.MethodPost, "/api/interaction", map[string]any{
		"summary": "Call about birthday",
		"person":  person.ID,
		"at":      "2026-10-18T14:00:00Z",
	})

	page := get(t, h, "/t/person/"+person.ID).Body.String()

	// The interaction summary must be present in the page.
	if !strings.Contains(page, "interaction") && !strings.Contains(page, "interactions") {
		t.Errorf("person detail with interactions should show an interaction count.\nPage: %s", truncate(page))
	}

	// There must not be a bare <time> element after the lede — either no time at
	// all or it is wrapped in a visible label like "Added". Extract just the lede.
	ledeStart := strings.Index(page, `class="sw-lede"`)
	if ledeStart < 0 {
		t.Fatal("could not find sw-lede on person detail page")
	}
	ledeEnd := strings.Index(page[ledeStart:], "</div>")
	if ledeEnd < 0 {
		t.Fatal("could not close sw-lede div")
	}
	lede := page[ledeStart : ledeStart+ledeEnd]

	timeIdx := strings.Index(lede, "<time ")
	if timeIdx >= 0 {
		beforeTime := lede[:timeIdx]
		if !strings.HasSuffix(strings.TrimSpace(beforeTime), "Added") &&
			!strings.Contains(beforeTime, "Added <time") &&
			!strings.Contains(beforeTime, "last ") {
			t.Errorf("person detail with interactions must not have a bare <time> element after the summary; the 'last …' date is already in the count badge.\nLede HTML: %s", truncate(lede))
		}
	}

	// Also check that no sw-detail__when span exists (creation-time metadata).
	if strings.Contains(page, `class="sw-detail__when`) {
		t.Error("person detail page must not have a sw-detail__when span — the count fact already shows last-contacted date")
	}
}

// TestPersonDetailZeroInteractionShowsAddedLabel asserts that a person detail
// page with zero interactions shows "Added" followed by one date in the lede,
// and no second bare timestamp appears anywhere. Covers acceptance item 2.
func TestPersonDetailZeroInteractionShowsAddedLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var person struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Mum Zero Interaction Test",
	}), &person)

	page := get(t, h, "/t/person/"+person.ID).Body.String()

	// Extract the lede for focused assertions.
	ledeStart := strings.Index(page, `class="sw-lede"`)
	if ledeStart < 0 {
		t.Fatal("could not find sw-lede on person detail page")
	}
	ledeEnd := strings.Index(page[ledeStart:], "</div>")
	if ledeEnd < 0 {
		t.Fatal("could not close sw-lede div")
	}
	lede := page[ledeStart : ledeStart+ledeEnd]

	// The lede must show "Added" before a date reference.
	if !strings.Contains(lede, "Added <time") && !strings.Contains(lede, "Added<time") {
		t.Errorf("zero-interaction person detail page must show 'Added' followed by a date in the lede.\nLede HTML: %s", truncate(lede))
	}

	// The time element itself must still be present (the date is not removed).
	if !strings.Contains(lede, "<time ") {
		t.Errorf("zero-interaction person detail page must contain a <time> element with the added date.\nLede HTML: %s", truncate(lede))
	}

	// No sw-detail__when span (creation-time metadata) should appear.
	if strings.Contains(page, `class="sw-detail__when`) {
		t.Error("zero-interaction person detail page must not have a sw-detail__when span")
	}
}
