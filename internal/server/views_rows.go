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
// yes-or-no field, the title as the link, its facts at the right. Records
// come in chronological order — overdue first, then today, this week, later,
// earlier (latest first), no date last, done last — without any intermediate
// section headings between them.

func (s *Server) rows(t *schema.Type, recs []*store.Record, now time.Time) string {
	dated := t.DayField()
	// Told apart across the whole listing, every group of it: an agent or
	// a person moving by controls meets them all on one page.
	told := s.recordsApart(t, recs)
	// What is in each, counted for the whole listing at once (records/glance_count.go).
	in := records.CountsOf(s.app.Store, t, recs, now)

	if dated == "" {
		// Undated types: note, action, person. No grouping needed.
		return s.rowsHTML(t, recs, 2, told, in)
	}

	// Dated types: sort into the global order without emitting headings.
	sorted := make([]*store.Record, len(recs))
	copy(sorted, recs)
	sort.SliceStable(sorted, func(i, j int) bool {
		oi := bucketOrder(t, sorted[i], dated, now)
		oj := bucketOrder(t, sorted[j], dated, now)
		if oi != oj {
			return oi < oj
		}
		// Within the same bucket, sort by date descending (latest first).
		a, _ := sorted[i].Fields[dated].(string)
		b, _ := sorted[j].Fields[dated].(string)
		return a > b
	})

	return s.rowsHTML(t, sorted, 2, told, in)
}

// bucketOrder returns an integer for which chronological bucket a record falls
// into. Lower values come first in the listing order.
func bucketOrder(t *schema.Type, rec *store.Record, dated string, now time.Time) int {
	if f := t.DoneField(); f != nil {
		if on, _ := rec.Fields[f.Name].(bool); on {
			return 7 // Done last
		}
	}
	v, _ := rec.Fields[dated].(string)
	day, _, ok := when.Stored(v, now) // a whole day its date, a moment in the person's zone
	if v == "" || !ok {
		return 5 // No date: after Earlier, before Done
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	d := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, now.Location())
	switch {
	case d.Before(today) && t.DoneField() == nil:
		return 4 // Earlier (only what can be done is late)
	case d.Before(today):
		return 1 // Overdue
	case d.Equal(today):
		return 2 // Today
	case d.Before(today.AddDate(0, 0, 7)):
		return 3 // This week
	}
	return 4 // Later (same bucket as Earlier for ordering)
}

// rowsHTML renders a single ordered list of all records with no group headings.
func (s *Server) rowsHTML(t *schema.Type, recs []*store.Record, level int, told map[string]string, in records.Counts) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<ol class="sw-plain sw-rows" data-dot="%d" aria-label="%s">`, s.dotOf(t.Name), template.HTMLEscapeString(schema.Plural(t.Name)))
	for _, rec := range recs {
		b.WriteString(s.row(t, rec, level, told[rec.ID], in))
	}
	b.WriteString("</ol>")
	return b.String()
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
