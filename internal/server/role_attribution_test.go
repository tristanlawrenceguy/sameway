package server_test

import (
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// Internal role names such as "the assistant", "an agent", and "the owner"
// must never appear on a record detail page's attribution text — the line
// under the title that says when something was made and by whom. A person
// reading the page aloud would not say "created by the assistant".

// TestDetailPageHidesTheAssistant checks that a note created via the API
// (which logs as "the assistant") does not show role identifiers in its
// lede/attribution text. Acceptance item 1.
func TestDetailPageHidesTheAssistant(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Create a note via the API with an agent User-Agent so provenance
	// picks up "the assistant" from the activity log.
	apiAs(t, h, "POST", "/api/note", `{"title":"Paint the shed"}`, map[string]string{
		"User-Agent": "Go-http-client/1.1",
	})

	recs := findRecords(t, a, "note")
	if len(recs) == 0 {
		t.Fatal("no notes found after creating one via API")
	}
	detail := get(t, h, "/t/note/"+recs[0].ID).Body.String()

	s := said(detail)

	// Acceptance item 1: "the assistant" must not appear in the page text.
	if strings.Contains(s, "by the assistant") {
		t.Errorf("detail page should not say \"by the assistant\"; got: %s", s)
	}

	// Also check the raw HTML for the same — attribution is rendered as
	// "by <from>" in whenMade(), so it may appear unescaped in HTML too.
	if strings.Contains(detail, `>by the assistant`) {
		t.Errorf("detail page HTML should not contain \"by the assistant\"; %s", truncate(detail))
	}
}

// TestDetailPageHidesAnAgent checks that an agent's contribution (logged as
// "an agent") is stripped from attribution on detail pages. Acceptance item 1.
func TestDetailPageHidesAnAgent(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Create a note via the API with an agent User-Agent. The provenance
	// for this record will include "an agent".
	apiAs(t, h, "POST", "/api/note", `{"title":"Order compost"}`, map[string]string{
		"User-Agent": "Go-http-client/1.1",
	})

	recs := findRecords(t, a, "note")
	if len(recs) == 0 {
		t.Fatal("no notes found after creating one via API")
	}
	detail := get(t, h, "/t/note/"+recs[0].ID).Body.String()

	s := said(detail)

	// Acceptance item 1: "an agent" must not appear in the page text.
	if strings.Contains(s, "an agent") {
		t.Errorf("detail page should not say \"an agent\"; got: %s", s)
	}
}

// TestDetailPageHidesTheOwner checks that "the owner" does not appear in
// attribution on record detail pages. Acceptance item 2: where a human
// created something, provenance is omitted rather than showing the role name.
func TestDetailPageHidesTheOwner(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Create a note via the API with "the owner's API token" as provenance
	// (this happens when an agent uses an API key).
	apiAs(t, h, "POST", "/api/note", `{"title":"Plant garlic"}`, map[string]string{
		"User-Agent": "Go-http-client/1.1",
	})

	recs := findRecords(t, a, "note")
	if len(recs) == 0 {
		t.Fatal("no notes found after creating via API")
	}
	detail := get(t, h, "/t/note/"+recs[0].ID).Body.String()

	s := said(detail)

	// Acceptance item 2: "the owner" must not appear in the page text.
	if strings.Contains(s, "by the owner") {
		t.Errorf("detail page should not say \"by the owner\"; got: %s", s)
	}
}

// TestDetailPageHidesCombinedRoles checks that a combination of role names
// ("the assistant, then an agent") is fully stripped from attribution.
func TestDetailPageHidesCombinedRoles(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Create multiple notes via API so provenance chains accumulate roles.
	for i := 0; i < 3; i++ {
		apiAs(t, h, "POST", "/api/note", `{"title":"Combined roles note"}`, map[string]string{
			"User-Agent": "Go-http-client/1.1",
		})
	}

	recs := findRecords(t, a, "note")
	if len(recs) == 0 {
		t.Fatal("no notes found after creating via API")
	}
	detail := get(t, h, "/t/note/"+recs[0].ID).Body.String()

	s := said(detail)

	// None of the role identifiers should appear.
	for _, bad := range []string{"by the assistant", "the assistant, then",
		"an agent", "by an agent"} {
		if strings.Contains(s, bad) {
			t.Errorf("detail page should not contain %q; got: %s", bad, s)
		}
	}
}

// TestImportStaysUnchanged checks that a real import (e.g. "an import from
// inbox.mbox") is NOT stripped — only internal role names are removed.
func TestImportStaysUnchanged(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Create the actual note first, then seed an import activity entry for it.
	rec, err := a.Store.Create("note", map[string]any{"title": "Imported note"})
	if err != nil {
		t.Fatal(err)
	}
	records.Record(a.Store, "system", records.Change{
		Action:    "imported",
		Component: "note",
		ID:        rec.ID,
		Detail:    "1 note from inbox.mbox",
		Ops:       records.Made(a.Store, "note", []string{rec.ID}),
	})

	detail := get(t, h, "/t/note/"+rec.ID).Body.String()
	s := said(detail)

	// The import source should still appear — it is real provenance.
	if !strings.Contains(s, "an import from inbox.mbox") {
		t.Errorf("detail page should say \"an import from inbox.mbox\"; got: %s", s)
	}

	// But role names must not sneak in alongside it.
	if strings.Contains(s, "by the assistant") || strings.Contains(s, "the owner") {
		t.Errorf("import provenance must not contain role identifiers; got: %s", s)
	}
}
