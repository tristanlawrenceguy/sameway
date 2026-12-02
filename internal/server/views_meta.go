package server

import (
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
	return template.HTML(`<div class="sw-lede">` + box + " " + s.facts(t, rec, factOpts{Made: true, Boxed: box != "", Chips: true, From: s.from(r, t, rec)}) + `</div>`)
}

// howMany says how many there are under a listing's title, and how many
// of them are done when the type keeps that, in the words a record says
// what is in it (records/glance_count.go).
func howMany(t *schema.Type, recs []*store.Record) template.HTML {
	text := schema.Count(len(recs), t.Name)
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

	// A day read from the thing (when a photo was taken) is not one a
	// person sets, so a file with none, a document, still says when.
	read := false
	if f, ok := t.Field(t.DayField()); ok {
		read = f.ReadOnly
	}
	if !day && !o.Made && (!t.HasDay() || read) {
		// For Person rows with count facts (interactions), skip: the summary
		// already contains date context ("1 interaction, last today"). Adding
		// a second bare <time> would be duplicate and unlabelled.
		hasCount := false
		for _, f := range facts {
			if f.Kind == "count" {
				hasCount = true
				break
			}
		}
		if !hasCount {
			timeHTML := s.happenedAfter("", rec.UpdatedAt, now)
			if t.Name == records.PersonType || t.Name == records.FileType || !t.HasDay() {
				out = strings.TrimSpace(out + " " + `<span class="sw-muted">Added ` + timeHTML + `</span>`)
			} else {
				out = strings.TrimSpace(out + " " + timeHTML)
			}
		}
	}
	if o.Made && t.Name != EntryType && t.Name != ReminderType && t.Name != TaskType && t.Name != records.PersonType && t.Name != "email" && t.Name != "event" && t.Name != "interaction" {
		out = strings.TrimSpace(out + " " + s.whenMade(t, rec, o.From))
	}
	// Zero-interaction persons on their own page need an "Added" label in the
	// lede; Made=true skips the list-row branch that handles this for other
	// types. Detect count facts so we only add it when there are none — a person
	// with interactions already shows the date inside the count badge.
	if o.Made && t.Name == records.PersonType {
		hasCount := false
		for _, f := range facts {
			if f.Kind == "count" {
				hasCount = true
				break
			}
		}
		if !hasCount && out == "" {
			timeHTML := s.happenedAfter("", rec.UpdatedAt, now)
			out = `<span class="sw-muted">Added ` + timeHTML + `</span>`
		}
	}
	return out
}

// whenMade says when a record was made, as a person reads a time, and where
// its words came from when that was not the owner and their assistant: an import, another
// person, or an action. A file's, a device's or an email's page
// already says what it is and who sent it. A reader from the internet is not told anyone's name.
func (s *Server) whenMade(t *schema.Type, rec *store.Record, from string) string {
	line := "Added " + s.happenedAfter("", rec.CreatedAt, s.now())
	if from != "" {
		line += " by " + template.HTMLEscapeString(from)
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
// was someone other than the owner and their assistant: an import, another
// person, an action. A file's, a device's or an email's page already says
// what it is and who sent it. A reader from the internet is not told anyone's name.
func (s *Server) from(r *http.Request, t *schema.Type, rec *store.Record) string {
	if t.Name == FileType || t.Name == devices.DeviceType || t.Name == records.EmailType {
		return ""
	}
	if w := s.app.Chat.For(records.VisitorOf(r.Context())).Writers().Of(t.Name, rec); w.Outside {
		words := stripRoles(w.Words)
		if words == "" {
			return ""
		}
		return words
	}
	return ""
}

// stripRoles removes any attribution entry that contains an internal role
// identifier ("the assistant", "an agent", "the owner") from the joined
// provenance string, so pages read naturally without machine language.
func stripRoles(s string) string {
	parts := strings.Split(s, ", then ")
	var kept []string
	for _, p := range parts {
		if !strings.Contains(p, "the assistant") &&
			!strings.Contains(p, "an agent") &&
			!strings.Contains(p, "the owner") {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, ", then ")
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
