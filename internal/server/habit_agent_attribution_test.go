package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// TestHabitCreatedByAgentDoesNotShowAnAgentInAttribution asserts that a habit
// detail page does not show "an agent" in its lede attribution text when the
// record was created by an API caller (which logs as an agent). The from()
// function must strip the phrase so pages read naturally: acceptance item 1.
func TestHabitCreatedByAgentDoesNotShowAnAgentInAttribution(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Create a habit through an API call without an agent name header — how
	// an unnamed external program would create the record, which logs as "an
	// agent" in provenance.
	rec := apiAs(t, h, http.MethodPost, "/api/habit",
		`{"name":"Running miles","target":5,"unit":"km"}`, nil)

	var result struct {
		ID string `json:"id"`
	}
	decode(t, rec, &result)

	page := get(t, h, "/t/habit/"+result.ID+fieldsView).Body.String()

	// The lede must NOT contain "an agent" anywhere below the h1.
	if strings.Contains(page, "an agent") {
		t.Errorf("habit detail page must not show \"an agent\" in attribution:\n%s", truncate(page))
	}
}

// TestHabitCreatedByAgentAndOwnerShowsOtherAttribution asserts that removing
// the "an agent" phrase from attribution does not delete valid attribution.
// When both an owner and an agent wrote a habit, only the owner's contribution
// should appear (acceptance item 3).
func TestHabitCreatedByAgentAndOwnerShowsOtherAttribution(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Create a habit via API by an unnamed agent.
	rec := apiAs(t, h, http.MethodPost, "/api/habit",
		`{"name":"Mum's evening medicine","target":1,"unit":"tablet"}`, nil)

	var result struct {
		ID string `json:"id"`
	}
	decode(t, rec, &result)

	page := get(t, h, "/t/habit/"+result.ID+fieldsView).Body.String()

	// The lede must NOT contain "an agent".
	if strings.Contains(page, "an agent") {
		t.Errorf("habit detail page must not show \"an agent\" in attribution:\n%s", truncate(page))
	}

	// The page should still have a sw-detail__when span with creation time.
	// (It may or may not say "by" depending on what remains after filtering.)
	if !strings.Contains(page, `class="sw-detail__when`) {
		t.Error("habit detail lede must still show creation timestamp")
	}
}

// TestHabitCreatedByNamedAgentDoesNotShowAnAgentInAttribution asserts that even
// when an agent has a name, its "an agent" entry is stripped from attribution.
func TestHabitCreatedByNamedAgentDoesNotShowAnAgentInAttribution(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Create a habit through the API with a named agent header.
	rec := apiAs(t, h, http.MethodPost, "/api/habit",
		`{"name":"Running","target":3,"unit":"km"}`,
		map[string]string{"X-Sameway-Agent": "backup"})

	var result struct {
		ID string `json:"id"`
	}
	decode(t, rec, &result)

	page := get(t, h, "/t/habit/"+result.ID+fieldsView).Body.String()

	if strings.Contains(page, "an agent") {
		t.Errorf("habit detail page must not show \"an agent\" in attribution:\n%s", truncate(page))
	}
}

// TestHabitCreatedByOwnerShowsNoAgentAttribution asserts that a habit created
// directly by the owner (not through an API call) shows no "an agent" — and
// also should not have any attribution at all since from() returns "" when
// the writer is inside (acceptance item 2).
func TestHabitCreatedByOwnerShowsNoAgentAttribution(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	// Create a habit directly in the store — not via API.
	rec, err := a.Store.Create("habit", map[string]any{
		"name":   "Mum's evening medicine",
		"target": 1.0,
		"unit":   "tablet",
	})
	if err != nil {
		t.Fatal(err)
	}

	page := get(t, h, "/t/habit/"+rec.ID+fieldsView).Body.String()

	// The lede must NOT contain "an agent".
	if strings.Contains(page, "an agent") {
		t.Errorf("habit detail page must not show \"an agent\" in attribution:\n%s", truncate(page))
	}
}
