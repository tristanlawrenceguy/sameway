package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// TestPersonListZeroInteractionHasAddedLabel verifies that a zero-interaction
// Person row on /t/person shows an "Added" label before its time element, so
// screen readers announce "Added 4 days ago" instead of a bare relative date.
// Covers acceptance items 1 and 2.
func TestPersonListZeroInteractionHasAddedLabel(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var rec struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Mum Added Label Test",
	}), &rec)

	body := get(t, h, "/t/person").Body.String()

	rowStart := strings.Index(body, `href="/t/person/`+rec.ID)
	if rowStart < 0 {
		t.Fatalf("could not find person row in page")
	}
	rowEnd := strings.Index(body[rowStart:], "</li>")
	if rowEnd < 0 {
		t.Fatalf("could not find end of person row")
	}
	row := body[rowStart : rowStart+rowEnd]

	// The row must contain "Added" immediately before a time element.
	if !strings.Contains(row, "Added <time") && !strings.Contains(row, "Added<time") {
		t.Errorf("zero-interaction person row should show an 'Added' label before the date.\nRow HTML: %s", truncate(row))
	}

	// The time element must still be present (the date is not removed).
	if !strings.Contains(row, "<time ") {
		t.Errorf("zero-interaction person row should still contain a <time> element with the date.\nRow HTML: %s", truncate(row))
	}
}

// TestPersonListInteractionNoDuplicateDate verifies that a Person row with
// interactions shows the interaction summary ("N interaction(s), last ...")
// and no duplicate bare <time> element follows it. The count facts already
// contain the date context, so a second time element would be redundant and
// bare (unlabelled). Covers acceptance items 2 and 3.
func TestPersonListInteractionNoDuplicateDate(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var per struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Mum Interaction Test",
	}), &per)

	postJSON(t, h, http.MethodPost, "/api/interaction", map[string]any{
		"summary": "Call about birthday",
		"person":  per.ID,
	})

	body := get(t, h, "/t/person").Body.String()

	rowStart := strings.Index(body, `href="/t/person/`+per.ID)
	if rowStart < 0 {
		t.Fatalf("could not find person row in page")
	}
	rowEnd := strings.Index(body[rowStart:], "</li>")
	if rowEnd < 0 {
		t.Fatalf("could not find end of person row")
	}
	row := body[rowStart : rowStart+rowEnd]

	// The interaction summary must be present.
	if !strings.Contains(row, "interaction") && !strings.Contains(row, "interactions") {
		t.Errorf("person with interactions should show an interaction count in the row.\nRow HTML: %s", truncate(row))
	}

	// No bare <time> element after the summary — either no time at all or it's
	// wrapped with a visible label like "Added".
	timeIdx := strings.Index(row, "<time ")
	if timeIdx >= 0 {
		// Check if there is an "Added" label before this time.
		beforeTime := row[:timeIdx]
		if !strings.HasSuffix(strings.TrimSpace(beforeTime), "Added") && !strings.Contains(beforeTime, "Added <time") {
			t.Errorf("person with interactions should not show a bare <time> element; the date is already in the interaction summary.\nRow HTML: %s", truncate(row))
		}
	}
}
