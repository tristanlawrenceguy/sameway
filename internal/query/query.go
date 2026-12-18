// Package query is one small grammar for asking which records: the same
// words in a collection block on the canvas, in a list page's address, in
// the assistant's find_records, on the command line and over the API, so
// a view a person makes and a view the model makes are the same view.
package query

import (
	"github.com/tristanlawrenceguy/sameway/internal/fold"
	"sort"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// Grammar is the whole language, written once and shown wherever a query
// can be typed.
const Grammar = "Each condition is field, operator, value with no spaces around the operator: " +
	"status=draft, status!=done, title~garden (contains), due<today, due>=+7d, tags=health (has), " +
	"body= (empty), due!= (set). Dates take 2026-10-01, today, tomorrow, yesterday, now, +7d, -1w, +3h. " +
	"id!=abc123 leaves one record out, which is how a record lists the others like it. " +
	"Order is a field name, or -field for the largest or newest first; created_at and updated_at work too."

// Cond is one condition.
type Cond struct {
	Field, Op, Value string
}

func (c Cond) String() string { return c.Field + c.Op + c.Value }

var ops = []string{"!=", "<=", ">=", "~", "<", ">", "="}

// Parse reads one condition against a type, so a wrong field is a clear
// error naming the fields there are.
func Parse(t *schema.Type, s string) (Cond, error) {
	s = strings.TrimSpace(s)
	at, op := -1, ""
	for _, o := range ops {
		if i := strings.Index(s, o); i > 0 && (at < 0 || i < at) {
			at, op = i, o
		}
	}
	if at < 0 {
		return Cond{}, &Refused{Type: t, Text: s} // refused.go
	}
	c := Cond{Field: strings.TrimSpace(s[:at]), Op: op, Value: strings.TrimSpace(s[at+len(op):])}
	if !known(t, c.Field) {
		return Cond{}, &Refused{Type: t, Field: c.Field}
	}
	return c, nil
}

// ParseAll reads every condition or says which one is wrong.
func ParseAll(t *schema.Type, where []string) ([]Cond, error) {
	var out []Cond
	for _, w := range where {
		if strings.TrimSpace(w) == "" {
			continue
		}
		c, err := Parse(t, w)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// Filter lists the records of a type that match every condition, in the
// order asked for, at most limit of them. now anchors relative dates.
func Filter(st *store.Store, t *schema.Type, where []string, order string, limit int, now time.Time) ([]*store.Record, error) {
	conds, err := ParseAll(t, where)
	if err != nil {
		return nil, err
	}
	field := strings.TrimPrefix(order, "-")
	if field != "" && !known(t, field) {
		return nil, &Refused{Type: t, Field: field, Order: true}
	}
	recs, err := st.List(t.Name, store.ListOptions{})
	if err != nil {
		return nil, err
	}
	// A ref is matched by the id it holds or by the title of what it
	// points at, read once per target.
	titles := map[string]string{}
	lookup := func(to, id string) string {
		key := to + "/" + id
		if title, ok := titles[key]; ok {
			return title
		}
		title := ""
		if target, err := st.Get(to, id); err == nil {
			if tt, ok := st.Types().Get(to); ok {
				title = tt.Called(id, target.Fields)
			}
		}
		titles[key] = title
		return title
	}
	out := []*store.Record{}
	for _, rec := range recs {
		if matchWith(t, rec, conds, now, lookup) {
			out = append(out, rec)
		}
	}
	if field != "" {
		Sort(t, out, order)
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// Match says whether a record meets every condition. A ref field matches
// on the id it holds; Filter also matches it on the target's title.
func Match(t *schema.Type, rec *store.Record, conds []Cond, now time.Time) bool {
	return matchWith(t, rec, conds, now, nil)
}

func matchWith(t *schema.Type, rec *store.Record, conds []Cond, now time.Time, lookup func(to, id string) string) bool {
	for _, c := range conds {
		if !matchOne(t, rec, c, now, lookup) {
			return false
		}
	}
	return true
}

func matchOne(t *schema.Type, rec *store.Record, c Cond, now time.Time, lookup func(to, id string) string) bool {
	kind := kindOf(t, c.Field)
	v := valueOf(rec, c.Field)
	if kind == "ref" && c.Value != "" {
		id, _ := v.(string)
		if id == c.Value {
			return c.Op == "=" || c.Op == "~"
		}
		if lookup != nil && id != "" {
			if f, ok := t.Field(c.Field); ok {
				return compare("string", lookup(f.To, id), c.Op, c.Value, now)
			}
		}
		return c.Op == "!="
	}
	if c.Value == "" {
		switch c.Op {
		case "=":
			return empty(v)
		case "!=":
			return !empty(v)
		}
	}
	if kind == "list" {
		items, _ := v.([]any)
		for _, it := range items {
			if compare("string", it, c.Op, c.Value, now) {
				return true
			}
		}
		return false
	}
	return compare(kind, v, c.Op, c.Value, now)
}

// compare is one typed comparison: dates as instants, numbers as numbers,
// words without regard to case.
func compare(kind string, v any, op, want string, now time.Time) bool {
	switch kind {
	case "datetime":
		have, ok1 := v.(string)
		wt, day, ok2 := parseDate(strings.TrimPrefix(want, "~"), now) // due=~Thursday, as a model writes "about"
		if !ok1 || !ok2 {
			return false
		}
		// A whole day is a day: due<=Thursday holds what is due on
		// Thursday, and due~Thursday is any time that day. A model wrote
		// the week's bounds as days, and the tasks on the last were missed.
		if day {
			ht, _, ok3 := storedDate(have, now)
			if !ok3 {
				return false
			}
			if op == "~" {
				op = "="
			}
			return ordered(strings.Compare(ht.Format("2006-01-02"), wt.In(now.Location()).Format("2006-01-02")), op)
		}
		ht, ok3 := storedMoment(have, now)
		if !ok3 {
			return false
		}
		return ordered(ht.Compare(wt), op)
	case "int", "float":
		have, ok1 := number(v)
		wantN, ok2 := number(want)
		if !ok1 || !ok2 {
			return false
		}
		switch {
		case have < wantN:
			return ordered(-1, op)
		case have > wantN:
			return ordered(1, op)
		}
		return ordered(0, op)
	case "bool":
		have, _ := v.(bool)
		wantB := want == "true" || want == "yes" || want == "1"
		return (have == wantB) == (op == "=" || op == "<=" || op == ">=")
	}
	have := text(v)
	switch op {
	case "~":
		return strings.Contains(fold.String(have), fold.String(want)) // as search reads words: Sao finds São
	case "=":
		return fold.Same(have, want) // one name in any case and form
	case "!=":
		return !fold.Same(have, want)
	}
	return ordered(fold.Compare(have, want), op)
}

func ordered(cmp int, op string) bool {
	switch op {
	case "=":
		return cmp == 0
	case "!=":
		return cmp != 0
	case "<":
		return cmp < 0
	case "<=":
		return cmp <= 0
	case ">":
		return cmp > 0
	case ">=":
		return cmp >= 0
	}
	return false
}

// Sort orders records by a field, "-field" for the largest or newest
// first; created_at and updated_at are the record's own times. Those with
// nothing in the field come last either way: "due soonest first" starts
// with what is due, not with what has no day.
func Sort(t *schema.Type, recs []*store.Record, order string) {
	desc := strings.HasPrefix(order, "-")
	field := strings.TrimPrefix(order, "-")
	kind := kindOf(t, field)
	sort.SliceStable(recs, func(i, j int) bool {
		if a, b := blank(valueOf(recs[i], field)), blank(valueOf(recs[j], field)); a != b {
			return b
		}
		less := lessThan(kind, valueOf(recs[i], field), valueOf(recs[j], field))
		if desc {
			return lessThan(kind, valueOf(recs[j], field), valueOf(recs[i], field))
		}
		return less
	})
}

// blank is a field with nothing in it: not a false or a zero, which say
// something.
func blank(v any) bool {
	s, isString := v.(string)
	return v == nil || isString && strings.TrimSpace(s) == ""
}

func lessThan(kind string, a, b any) bool {
	switch kind {
	case "int", "float":
		x, _ := number(a)
		y, _ := number(b)
		return x < y
	case "bool":
		x, _ := a.(bool)
		y, _ := b.(bool)
		return !x && y
	case "date", "datetime":
		return text(a) < text(b) // RFC 3339, which sorts as it should
	}
	return fold.Less(text(a), text(b)) // Émile with E, Item 2 before Item 10
}
