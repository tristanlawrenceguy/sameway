package search

import (
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/relate"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// allRecords returns every searchable record with score 0 so an empty query
// lists everything instead of nothing.
func allRecords(st *store.Store, types *schema.Set) []Hit {
	var hits []Hit
	for _, t := range types.Types {
		if Skip[t.Name] || t.Internal && t.Name != "block" {
			continue
		}
		recs, err := st.List(t.Name, store.ListOptions{})
		if err != nil {
			continue
		}
		for _, rec := range recs {
			title, body := texts(t, rec, Reader{Now: time.Now()})
			h := Hit{Type: t.Name, ID: rec.ID, Title: title, Snippet: body, score: 0}
			if t.Name == "block" {
				h.Href = "/canvas/" + rec.ID
			} else {
				h.Href = relate.Page(t.Name, rec.ID)
			}
			hits = append(hits, h)
		}
	}
	return hits
}
