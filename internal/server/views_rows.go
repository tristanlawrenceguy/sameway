package server

import (
	"fmt"
	"html/template"
	"sort"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/trim"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// A listing is rows: a checkbox at the front when the record has a
// yes-or-no field, the title as the link, its facts at the right. All
// records appear in one flat ordered list; each keeps its own timestamp
// paragraph and heading. No intermediate machine-generated grouping headings
// such as "Earlier", "No date", or "Overdue".

func (s *Server) rows(t *schema.Type, recs []*store.Record, now time.Time) string {
	dated := t.DayField()
	var b strings.Builder
	// Told apart across the whole listing, every group of it: an agent or
	// a person moving by controls meets them all on one page.
	told := s.recordsApart(t, recs)
	// What is in each, counted for the whole listing at once (records/glance_count.go).
	in := records.CountsOf(s.app.Store, t, recs, now)

	if dated == "" {
		fmt.Fprintf(&b, `<ol class="sw-plain sw-rows" data-dot="%d" aria-label="%s">`, s.dotOf(t.Name), template.HTMLEscapeString(schema.Plural(t.Name)))
		for _, rec := range recs {
			b.WriteString(s.row(t, rec, 2, told[rec.ID], in))
		}
		b.WriteString("</ol>")
		return b.String()
	}

	// Dated types: sort into a single flat list. Done records go last;
	// among non-done, undated records go after all dated ones.
	sorted := make([]*store.Record, len(recs))
	copy(sorted, recs)
	sort.SliceStable(sorted, func(i, j int) bool {
		return rowSortLess(t, sorted[i], sorted[j], dated, now)
	})

	fmt.Fprintf(&b, `<ol class="sw-plain sw-rows" data-dot="%d" aria-label="%s">`, s.dotOf(t.Name), template.HTMLEscapeString(schema.Plural(t.Name)))
	for _, rec := range sorted {
		b.WriteString(s.row(t, rec, 2, told[rec.ID], in))
	}
	b.WriteString("</ol>")
	return b.String()
}

// rowSortLess returns true when rec i should appear before rec j in the flat list:
// done records go last, undated non-done after dated, and dated by day descending.
func rowSortLess(t *schema.Type, i, j *store.Record, dated string, now time.Time) bool {
	ki := rowSortGroup(t, i, dated, now)
	kj := rowSortGroup(t, j, dated, now)
	if ki != kj {
		return ki < kj
	}
	// Same group: sort by day descending (latest first).
	vi, _, okI := when.Stored(i.Fields[dated].(string), now)
	vj, _, okJ := when.Stored(j.Fields[dated].(string), now)
	if okI && okJ {
		return vi.After(vj)
	}
	// Within undated group, keep original order.
	return false
}

// rowSortGroup returns the group for a record: 0=dated non-done, 1=undated non-done, 2=done.
func rowSortGroup(t *schema.Type, rec *store.Record, dated string, now time.Time) int {
	if f := t.DoneField(); f != nil {
		if on, _ := rec.Fields[f.Name].(bool); on {
			return 2
		}
	}
	v, _ := rec.Fields[dated].(string)
	_, _, ok := when.Stored(v, now)
	if v == "" || !ok {
		return 1
	}
	return 0
}

// row is one record: its box, its title, its facts. Only a primary toggle
// (done/completed/complete/finished) gets a checkbox in the row; secondary
// settings like pinned or show are shown as badges instead. told is what
// tells it from another row with its title, read after the title by its
// link and its box, or "". in is what is in the listing's records,
// counted once for all of them.
func (s *Server) row(t *schema.Type, rec *store.Record, level int, told string, in records.Counts) string {
	class, box := "sw-row", ""
	if t.DoneField() != nil {
		if props, ok := s.markOf(t, rec); ok {
			props["quiet"] = true
			props["context"] = withContext(str(props["context"], ""), told)
			box = string(s.component("mark", props))
			if on, _ := props["checked"].(bool); on {
				class += " sw-row--done"
			}
		}
	}
	// A title cut short for the row keeps its whole on the link, for a
	// pointer that rests on it.
	full := s.title(t, rec)
	whole := ""
	if short := trim.Title(full); short != full {
		whole = ` title="` + template.HTMLEscapeString(full) + `"`
	}
	// An aria-label on the link carries the words that tell it apart so
	// two rows of one title still differ (WCAG 2.4.9, design/foundations/names.md).
	// The visible text is only the title (acceptance: no raw field names in heading links).
	titleText := template.HTMLEscapeString(trim.Title(full))
	fullAccessibleName := titleText
	if told != "" {
		fullAccessibleName += " (" + template.HTMLEscapeString(told) + ")"
	}
	return fmt.Sprintf(`<li class="%s">%s<h%d class="sw-row__title"><a class="sw-row__link" href="/t/%s/%s"%s aria-label="%s">%s</a></h%d><p class="sw-row__meta">%s</p></li>`,
		class, box, level, t.Name, rec.ID, whole, fullAccessibleName, titleText, level, s.facts(t, rec, factOpts{Boxed: box != "", Counts: in}))
}
