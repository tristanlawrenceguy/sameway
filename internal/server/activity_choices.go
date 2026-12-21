package server

import (
	stdcmp "cmp"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// logChoices is what the log can be narrowed by, read from what is in
// it: who made a change, and what kind of thing was changed.
func (s *Server) logChoices(all []*store.Record) (whos, kinds []logChoice) {
	seen := map[string]bool{}
	for _, e := range all {
		if w := s.whoOf(e); !seen["who:"+w.value] {
			seen["who:"+w.value] = true
			whos = append(whos, w)
		}
		if k := kindOf(e); k.label != "" && !seen["kind:"+k.value] {
			seen["kind:"+k.value] = true
			kinds = append(kinds, k)
		}
	}
	// You first, then the assistant and the system, then others by name.
	rank := map[string]int{"you": 0, "assistant": 1, "system": 2}
	slices.SortStableFunc(whos, func(a, b logChoice) int {
		ra, oka := rank[a.value]
		rb, okb := rank[b.value]
		if !oka {
			ra = 3
		}
		if !okb {
			rb = 3
		}
		return stdcmp.Or(stdcmp.Compare(ra, rb), strings.Compare(a.label, b.label))
	})
	slices.SortStableFunc(kinds, func(a, b logChoice) int { return strings.Compare(a.label, b.label) })
	return whos, kinds
}

// logKeep is the rest of the page's address, carried through a new
// narrowing as hidden fields, name by name in order.
func logKeep(q url.Values) (keep url.Values, hidden []any) {
	// The page's other address fields, but not the page number: a new
	// narrowing starts at its first page.
	keep = url.Values{}
	for name, vals := range q {
		if name != "page" && !slices.Contains(activityParams, name) {
			keep[name] = vals
		}
	}
	for _, name := range slices.Sorted(maps.Keys(keep)) {
		for _, v := range keep[name] {
			hidden = append(hidden, map[string]any{"name": name, "value": v})
		}
	}
	return keep, hidden
}
