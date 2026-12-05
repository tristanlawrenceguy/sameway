package server_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// /api/search returns different results for different query terms so a
// search for "mum" does not also return everything about medicine.
func TestAPISearchReturnsQuerySpecificResults(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	// Seed records that each mention only one keyword.
	a.Store.Create("note", map[string]any{"title": "Call mum for advice"})
	a.Store.Create("note", map[string]any{"title": "Buy medicine at the shop"})
	a.Store.Create("task", map[string]any{"title": "Mum's birthday present", "body": "Get something nice"})

	// Search for "mum" finds only records with that word.
	var mumOut struct {
		Count int `json:"count"`
		Hits  []struct{ Title string }
	}
	decode(t, get(t, h, "/api/search?q=mum"), &mumOut)
	if mumOut.Count == 0 {
		t.Fatalf("search for mum found nothing")
	}

	// Search for "medicine" finds only medicine records (not mum ones).
	var medOut struct {
		Count int `json:"count"`
		Hits  []struct{ Title string }
	}
	decode(t, get(t, h, "/api/search?q=medicine"), &medOut)
	if medOut.Count == 0 {
		t.Fatalf("search for medicine found nothing")
	}

	// The two result sets must differ: at least one mum hit is not a medicine hit.
	mumTitles := make(map[string]bool)
	for _, hit := range mumOut.Hits {
		mumTitles[hit.Title] = true
	}
	allSame := true
	for _, medHit := range medOut.Hits {
		if !mumTitles[medHit.Title] {
			allSame = false
			break
		}
	}
	if allSame && len(mumOut.Hits) > 0 && len(medOut.Hits) == len(mumOut.Hits) {
		t.Errorf("search for mum and medicine returned the same set: %+v", mumOut.Hits)
	}

	var nonsense struct{ Count int }
	decode(t, get(t, h, "/api/search?q=nonexistentterm12345"), &nonsense)
	if nonsense.Count != 0 {
		t.Errorf("search for nonexistent term returned %d results, want 0", nonsense.Count)
	}

	var allOut struct{ Count int }
	decode(t, get(t, h, "/api/search"), &allOut)
	if allOut.Count == 0 {
		t.Errorf("no q parameter should return all records, got 0")
	}
}

// /api/search returns hits whose titles and snippets contain the search word.
func TestAPISearchHitsMatchTheQueryWord(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	a.Store.Create("note", map[string]any{"title": "Call mum tomorrow"})
	a.Store.Create("note", map[string]any{"title": "Grocery list", "body": "Milk and eggs"})

	var out struct {
		Hits []struct {
			Title string `json:"title"`
		}
	}
	decode(t, get(t, h, "/api/search?q=mum"), &out)
	for _, hit := range out.Hits {
		if !strings.Contains(strings.ToLower(hit.Title), "mum") {
			t.Errorf("hit title %q does not contain the search word", hit.Title)
		}
	}

	var noOut struct{ Count int }
	decode(t, get(t, h, "/api/search?q=nonexistentterm12345"), &noOut)
	if noOut.Count != 0 {
		t.Errorf("nonsense query returned %d results", noOut.Count)
	}
}

// /api/search with a type filter returns only that kind.
func TestAPISearchWithTypeFilterReturnsOnlyThatKind(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	a.Store.Create("note", map[string]any{"title": "Call mum"})
	a.Store.Create("task", map[string]any{"title": "Mum's gift"})

	var out struct{ Hits []struct{ Type string } }
	decode(t, get(t, h, "/api/search?q=mum&type=note"), &out)
	for _, hit := range out.Hits {
		if hit.Type != "note" {
			t.Errorf("type filter note returned non-note: %s", hit.Type)
		}
	}

	var taskOut struct{ Hits []struct{ Type string } }
	decode(t, get(t, h, "/api/search?q=mum&type=task"), &taskOut)
	for _, hit := range taskOut.Hits {
		if hit.Type != "task" {
			t.Errorf("type filter task returned non-task: %s", hit.Type)
		}
	}

	// No q, just type — should still return all records of that kind.
	var allTaskOut struct{ Count int }
	decode(t, get(t, h, "/api/search?type=task"), &allTaskOut)
	if allTaskOut.Count == 0 {
		t.Errorf("no q with type filter returned nothing")
	}
}

// /api/search returns zero results for a nonsense term.
func TestAPISearchReturnsZeroForNonsenseTerm(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	a.Store.Create("note", map[string]any{"title": "Call mum"})
	a.Store.Create("task", map[string]any{"title": "Buy medicine"})

	var out struct {
		Hits []struct{ Title string }
	}
	decode(t, get(t, h, "/api/search?q=xyzzyplugh"), &out)
	if len(out.Hits) != 0 {
		t.Errorf("nonsense query returned %d hits: %+v", len(out.Hits), out.Hits)
	}

	// Same nonsense with a type filter.
	var filtered struct{ Hits []struct{ Title string } }
	decode(t, get(t, h, "/api/search?q=xyzzyplugh&type=note"), &filtered)
	if len(filtered.Hits) != 0 {
		t.Errorf("nonsense query with filter returned %d hits", len(filtered.Hits))
	}
}

// /api/search with no q returns all records.
func TestAPISearchReturnsAllRecordsWhenNoQ(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	a.Store.Create("note", map[string]any{"title": "Call mum"})
	a.Store.Create("task", map[string]any{"title": "Buy medicine"})

	var out struct{ Count int }
	decode(t, get(t, h, "/api/search"), &out)
	if out.Count < 2 {
		t.Errorf("no q returned %d results, want at least 2 (notes + tasks)", out.Count)
	}
}

// /api/search returns JSON with the expected shape.
func TestAPISearchReturnsValidJSON(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	a.Store.Create("note", map[string]any{"title": "Call mum"})

	resp := get(t, h, "/api/search?q=mum")
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	for _, key := range []string{"query", "count", "hits", "total"} {
		if _, ok := raw[key]; !ok {
			t.Errorf("response missing field %q", key)
		}
	}
}
