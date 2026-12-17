package server

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/devices"
	"github.com/tristanlawrenceguy/sameway/internal/records"

	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// The few words a page says about a record beside its title: its box, its
// state, the day that matters to it, what it belongs to, when it was made.

// lede is the line under a record's title: its box when it has one, its
// facts as chips, then when it was made. On the record's own page the box
// is labelled with its word via aria-label (task 0317); the record is the
// page's heading, so no chip says the state a second time.
func (s *Server) lede(r *http.Request, t *schema.Type, rec *store.Record) template.HTML {
	box := ""
	if props, ok := s.markOf(t, rec); ok {
		delete(props, "context")
		props["quiet"] = true
		props["ariaLabel"] = props["label"].(string)
		box = string(s.component("mark", props))
	}
	// A div, not a p: a form inside a p ends the p, and the line came apart.
	facts := s.facts(t, rec, factOpts{Made: true, Boxed: box != "", Chips: true, From: s.from(r, t, rec)})
	if facts == "" {
		return template.HTML(`<div class="sw-lede">` + box + `</div>`)
	}
	return template.HTML(`<div class="sw-lede">` + box + " · " + facts + `</div>`)
}

// countText says "N <label>" or "1 <label>" using the type's label-aware
// plural/singular forms. It is a helper for howMany and listSaid, which
// both need to show counts with custom labels instead of raw names.
func countText(n int, t *schema.Type) string {
	if n == 1 {
		return "1 " + t.DisplayLabel(false)
	}
	return fmt.Sprint(n) + " " + t.DisplayLabel(true)
}

// howMany says how many there are under a listing's title, and how many
// of them are done when the type keeps that, in the words a record says
// what is in it (records/glance_count.go).
func howMany(t *schema.Type, recs []*store.Record) template.HTML {
	text := countText(len(recs), t)
	if f := t.DoneField(); f != nil {
		done := 0
		for _, rec := range recs {
			if on, _ := rec.Fields[f.Name].(bool); on {
				done++
			}
		}
		if done > 0 {
			text += " · " + records.DoneWords(f, done)
		}
	}
	return template.HTML(`<p class="sw-lede">` + template.HTMLEscapeString(text) + `</p>`)
}

// factOpts says how the facts are shown: Made adds when the record was
// made; Boxed leaves out the done chip because a box already shows it;
// Chips draws the day and what it belongs to as chips rather than words,
// and words are short, the way a row says them. Counts is what is in the
// records of the listing the row is in, counted for all of them at once;
// nil counts it for this record alone.
type factOpts struct {
	Made, Boxed, Chips bool
	Counts             records.Counts
	// From is who wrote the record's words, with Made; see from.
	From string
}

// facts is what a record says at a glance (records/glance.go), as chips under its
// title or short words at a row's right: the same on its own page as in
// its list. With no day to say, a row says when the record last changed;
// the record's own page says when it was made.
func (s *Server) facts(t *schema.Type, rec *store.Record, o factOpts) string {
	now := s.now()
	facts := records.Glance(s.app.Store, t, rec, now, s.h24(), o.Counts)
	// For entries on their own page (the lede), drop the ref habit so screen
	// readers do not hear a bare habit name concatenated with the creation time.
	// The association is rendered in the fields section below.  List rows
	// keep it, because the title alone does not identify the entry there.
	if t.Name == EntryType && o.Made {
		filtered := facts[:0]
		for _, f := range facts {
			if f.Kind != "ref" || f.Field != "habit" {
				filtered = append(filtered, f)
			}
		}
		facts = filtered
	}
	day := false
	for _, f := range facts {
		day = day || f.Kind == "day"
	}
	boxed := ""
	if o.Boxed {
		boxed = s.boxed(t, rec)
	}
	out := s.glanceHTML(facts, o.Chips, boxed)

	// When is said once. A day of its own says it, and so does a count
	// that carries one (a person's interactions, last today). Else the
	// record's page says when it was added and who by, and so does its
	// row, unless its type keeps a day this record has none of: a task
	// with no day due is not one to date by when it was typed in.
	said := false
	for _, f := range facts {
		said = said || f.Kind == "day" || f.Kind == "count"
	}
	read := false // a day read from the thing, a photo's, is not one a person sets
	if f, ok := t.Field(t.DayField()); ok {
		read = f.ReadOnly
	}
	if !said && (o.Made || !t.HasDay() || read) {
<<<<<<< HEAD
		out = strings.TrimSpace(out + " · " + s.whenMade(rec, o))
=======
		if out == "" {
			out = s.whenMade(rec, o)
		} else {
			out = out + " · " + s.whenMade(rec, o)
		}
>>>>>>> origin/main
	}
	return out
}

// whenMade says when a record was added, as a person reads a time, and on
// its own page where its words came from when that was not the owner and
// their assistant (from). One word, Added, for every kind of record: a
// note that says Created beside a habit that says Added reads as two
// different facts.
func (s *Server) whenMade(rec *store.Record, o factOpts) string {
	line := "Added " + s.happenedAfter("", rec.CreatedAt, s.now())
	if !o.Made {
		return `<span class="sw-muted">` + line + `</span>`
	}
	if o.From != "" {
		line += " by " + template.HTMLEscapeString(o.From)
	}
	return `<span class="sw-detail__when sw-muted sw-small">` + line + `</span>`
}

// happened is when something happened, as a person reads it (3 days ago),
// in a <time> holding the moment, with the date in full for a pointer
// when the words leave it out.
func (s *Server) happened(class string, at, now time.Time) string {
	words := when.Ago(at, now, s.h24())
	full := ""
	if when.LeavesDateOut(words) {
		full = when.Full(at.UTC().Format(time.RFC3339), now.Location(), s.h24())
	}
	return timeHTML(class, at.UTC().Format(time.RFC3339), full, template.HTML(template.HTMLEscapeString(words)))
}

// from is who wrote a record's words, said once on its page, when that
// was someone from outside: an import, another person, an action
// (records.Writer.Said). A file's, a device's or an email's page already
// says what it is and who sent it. A reader from the internet is not told
// anyone's name.
func (s *Server) from(r *http.Request, t *schema.Type, rec *store.Record) string {
	if t.Name == FileType || t.Name == devices.DeviceType || t.Name == records.EmailType {
		return ""
	}
	return s.app.Chat.For(records.VisitorOf(r.Context())).Writers().Of(t.Name, rec).Said
}

// dotOf is the colour a list wears everywhere it appears: the sidebar,
// a page title, the crumbs, a block drawn from it, a search result. The
// person's own types take the six list colours in order; an internal
// type has none.
// The colours go to the lists a person sees, in order, so the few on show
// each have their own; a type with nothing in it yet counts only for itself.
func (s *Server) dotOf(typeName string) int {
	n := 0
	for _, t := range s.app.Types.Types {
		if t.Internal || t.Name == EntryType || (t.Name != typeName && !s.listed(t)) {
			continue
		}
		n++
		if t.Name == typeName {
			return (n-1)%6 + 1
		}
	}
	return 0
}

// happenedAfter is happened after a word such as deleted: deleted today at
// 2pm, not deleted Today at 2pm.
func (s *Server) happenedAfter(class string, at, now time.Time) string {
	h := s.happened(class, at, now)
	for _, w := range []string{">Today", ">Yesterday"} {
		h = strings.Replace(h, w, ">"+strings.ToLower(w[1:2])+w[2:], 1)
	}
	return h
}
