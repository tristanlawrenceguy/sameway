package search_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/search"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// Different queries return different results so searching for "mum" does
// not also return everything about medicine.
func TestDifferentQueriesReturnDifferentResults(t *testing.T) {
	t.Parallel()
	types, err := schema.Load(filepath.Join("..", "..", "examples", "workspaces", "starter", "schema"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(":memory:", types)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	r := search.Reader{Now: time.Now()}

	mumHits, _ := search.Matches(st, types, "mum", r)
	if len(mumHits) > 0 {
		t.Fatalf("empty store should return no hits for mum")
	}

	st.Create("note", map[string]any{"title": "Call mum"})
	st.Create("note", map[string]any{"title": "Buy medicine"})

	mumRes, _ := search.Matches(st, types, "mum", r)
	if len(mumRes) == 0 {
		t.Fatal("search for mum found nothing")
	}

	medRes, _ := search.Matches(st, types, "medicine", r)
	if len(medRes) == 0 {
		t.Fatal("search for medicine found nothing")
	}

	mumTitles := make(map[string]bool)
	for _, h := range mumRes {
		mumTitles[h.Title] = true
	}
	allSame := true
	for _, h := range medRes {
		if !mumTitles[h.Title] {
			allSame = false
			break
		}
	}
	if allSame && len(mumRes) > 0 && len(medRes) == len(mumRes) {
		t.Errorf("queries mum and medicine returned the same results")
	}
}

// A nonsense term returns zero hits so a person knows nothing matched.
func TestNonsenseTermReturnsZeroHits(t *testing.T) {
	t.Parallel()
	types, err := schema.Load(filepath.Join("..", "..", "examples", "workspaces", "starter", "schema"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(":memory:", types)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	r := search.Reader{Now: time.Now()}
	st.Create("note", map[string]any{"title": "Call mum"})

	hits, _ := search.Matches(st, types, "xyzzyplugh12345", r)
	if len(hits) != 0 {
		t.Errorf("nonsense term returned %d hits, want 0: %+v", len(hits), hits)
	}

	// Also with a type filter.
	hits = findForType(st, types, "xyzzyplugh12345", "note")
	if len(hits) != 0 {
		t.Errorf("nonsense term with filter returned %d hits", len(hits))
	}
}

// Empty query returns all records so the default list works.
func TestEmptyQueryReturnsAllRecords(t *testing.T) {
	t.Parallel()
	types, err := schema.Load(filepath.Join("..", "..", "examples", "workspaces", "starter", "schema"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(":memory:", types)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	r := search.Reader{Now: time.Now()}
	st.Create("note", map[string]any{"title": "Call mum"})
	st.Create("task", map[string]any{"title": "Buy medicine"})

	hits, _ := search.Matches(st, types, "", r)
	if len(hits) < 2 {
		t.Errorf("empty query returned %d hits, want at least 2", len(hits))
	}

	// Whitespace-only also returns all.
	hits, _ = search.Matches(st, types, "   ", r)
	if len(hits) < 2 {
		t.Errorf("whitespace query returned %d hits, want at least 2", len(hits))
	}
}

// type filter on empty q still returns all records of that kind.
func TestEmptyQueryWithTypeFilter(t *testing.T) {
	t.Parallel()
	types, err := schema.Load(filepath.Join("..", "..", "examples", "workspaces", "starter", "schema"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(":memory:", types)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	st.Create("note", map[string]any{"title": "Call mum"})
	st.Create("task", map[string]any{"title": "Buy medicine"})

	hits := findForType(st, types, "", "note")
	if len(hits) == 0 {
		t.Errorf("empty query with type=note returned nothing")
	}
	for _, h := range hits {
		if h.Type != "note" {
			t.Errorf("type filter note returned %s", h.Type)
		}
	}

	hits = findForType(st, types, "", "task")
	if len(hits) == 0 {
		t.Errorf("empty query with type=task returned nothing")
	}
	for _, h := range hits {
		if h.Type != "task" {
			t.Errorf("type filter task returned %s", h.Type)
		}
	}
}

func findForType(st *store.Store, types *schema.Set, q, only string) []search.Hit {
	hits, _ := search.Matches(st, types, q, search.Reader{Now: time.Now()})
	return search.Of(hits, only)
}
