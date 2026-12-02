package automate

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/fold"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// What a person keeps doing by hand, Sameway offers to do for them, with
// the reason in one sentence (state/vision.md: it "has watched enough to
// offer it and can say why"). The watching is of the log every change
// already goes through, so nothing more is kept about anyone, and it is
// plain counting, with no model: an offer is made only when what was done
// says it by itself.
//
//   - Made again and again, on a rhythm: the same task made three times a
//     week apart is offered its repeat, "every Thursday", so the fourth
//     comes back on its own (learn_again.go).
//   - Tagged by hand again and again: the same tag given to three emails
//     in two weeks is offered as an action that tags the new ones, checked
//     against the person's past choices.
//   - Put off again and again: a task moved to a later day three times is
//     offered to be kept with no day, no longer late (learn_again.go).
//
// Each is a question like any other: Yes is one change, in the log, and
// undone like any other; No is an answer, and it is not asked again.
// Only the owner is watched, and what the assistant did because it was
// asked counts as theirs for what is made, never for a tag: an action
// that learnt from its own tags would be following itself. One question
// waits at a time: while another does, nothing is offered, and it is
// offered the next time the same thing is done.

const (
	learnAfter  = 3                   // times, before it is offered
	learnWithin = 14 * 24 * time.Hour // for what has no rhythm of its own
)

// learn looks at one change for something done often enough to offer.
func (s *Service) learn(actor string, c records.Change) {
	if s.Chat == nil || c.Undoes != "" || c.By != "" || actor != "human" && actor != "assistant" || len(c.Ops) != 1 {
		return // many at once is an import, or the assistant sorting: not a habit
	}
	op := c.Ops[0]
	t, ok := s.Store.Types().Get(op.Type)
	if !ok || t.Internal || t.Name == records.ActionType {
		return
	}
	if op.After == nil {
		return
	}
	// A page makes a thing empty and its name and day are written after,
	// so it is made, for this, when either comes to be what it is.
	for _, f := range []string{t.Title, t.DayField()} {
		if f != "" && op.After[f] != nil && fmt.Sprint(op.After[f]) != fmt.Sprint(op.Before[f]) {
			s.madeAgain(t, op.ID)
			break
		}
	}
	if op.Before != nil && actor == "human" {
		s.taggedAgain(t, op)
		s.putOffAgain(t, op) // learn_again.go
	}
}

// offerOnce puts a question learnt from use to the person, once for key.
func (s *Service) offerOnce(key string, q Question, call map[string]any) {
	key = "offered:" + key
	if s.Store.Meta(key) != "" {
		return
	}
	waiting, _ := s.Store.List(records.ProposalType, store.ListOptions{})
	for _, p := range waiting {
		if p.Fields["state"] == "pending" {
			return
		}
	}
	if r := s.Chat.Ask(q, call); r.IsErr {
		return
	}
	s.Store.SetMeta(key, s.Now().UTC().Format(time.RFC3339))
}

// taggedAgain counts a tag the person put on a record themselves, and
// offers an action that gives it to new ones once it was three.
func (s *Service) taggedAgain(t *schema.Type, op records.Op) {
	if _, ok := t.Field("tags"); !ok || s.Model == nil || s.Model() == nil {
		return // nothing to tag, or nobody to read what comes
	}
	before := map[string]bool{}
	for _, v := range records.StringList(op.Before["tags"]) {
		before[fold.Key(v)] = true
	}
	for _, tag := range records.StringList(op.After["tags"]) {
		if before[fold.Key(tag)] || strings.TrimSpace(tag) == "" {
			continue
		}
		key := "tag:" + t.Name + ":" + fold.Key(tag)
		if n := s.timesWithin("use:"+key, learnWithin); n >= learnAfter {
			s.offerTagging(t, tag, n, key)
		}
	}
}

// timesWithin notes one more time under key and says how many there were
// within the span, this one included.
func (s *Service) timesWithin(key string, span time.Duration) int {
	var times []time.Time
	json.Unmarshal([]byte(s.Store.Meta(key)), &times)
	now := s.Now().UTC()
	kept := []time.Time{now}
	for _, at := range times {
		if now.Sub(at) < span {
			kept = append(kept, at)
		}
	}
	raw, _ := json.Marshal(kept)
	s.Store.SetMeta(key, string(raw))
	return len(kept)
}

// offerTagging asks whether new records of the type should be given the
// tag for the person: by the action that already tags them, given one
// more tag, or by a new one. An action that gives every tag gives this
// one already.
func (s *Service) offerTagging(t *schema.Type, tag string, n int, key string) {
	many := strings.ToLower(schema.Plural(t.Name))
	q := Question{
		Ask:    fmt.Sprintf("Tag new %s “%s” for you, when it fits?", many, tag),
		Detail: fmt.Sprintf("You have given %d %s that tag yourself in the last two weeks. Each one tagged for you says so, and you can take the tag off.", n, many),
		Yes:    "Tag them for me", No: "Not now",
	}
	actions, _ := s.Store.List(records.ActionType, store.ListOptions{})
	for _, a := range actions {
		if a.Fields["kind"] != "classify" || a.Fields["what"] != t.Name || a.Fields["when"] != "added" {
			continue
		}
		tags := records.StringList(a.Fields["tags"])
		if len(tags) == 0 {
			return
		}
		for _, has := range tags {
			if fold.Same(has, tag) {
				return
			}
		}
		s.offerOnce(key, q, map[string]any{"tool": "update_record", "type": records.ActionType, "id": a.ID, "fields": map[string]any{"tags": append(tags, tag)}})
		return
	}
	s.offerOnce(key, q, map[string]any{"tool": "create_record", "type": records.ActionType, "fields": map[string]any{
		"title": "Tag new " + many, "kind": "classify", "when": "added", "what": t.Name, "tags": []string{tag}, "check": true}})
}

// madeAgain offers a record its repeat when it is the third of the same
// name made by hand, each the same time after the last.
func (s *Service) madeAgain(t *schema.Type, id string) {
	repeat, day := repeatField(t), t.DayField()
	if repeat == "" || day == "" || t.Title == "" {
		return
	}
	rec, err := s.Store.Get(t.Name, id)
	if err != nil {
		return
	}
	title := strings.TrimSpace(fmt.Sprint(rec.Fields[t.Title]))
	recs, err := s.Store.List(t.Name, store.ListOptions{Limit: 500})
	if err != nil || title == "" {
		return
	}
	var days []time.Time
	for _, r := range recs {
		at, _, ok := when.Parse(fmt.Sprint(r.Fields[day]), s.Now())
		if !fold.Same(fmt.Sprint(r.Fields[t.Title]), title) || !ok {
			continue
		}
		if set, _ := r.Fields[repeat].(string); set != "" {
			return // it comes back already
		}
		days = append(days, at)
	}
	if len(days) < learnAfter {
		return
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })
	words, apart := rhythm(days[len(days)-learnAfter:]) // learn_again.go
	if _, ok := when.ParseRepeat(words, s.Now()); words == "" || !ok {
		return
	}
	latest := rec
	for _, r := range recs { // the repeat goes on the one that falls last
		if at, _, ok := when.Parse(fmt.Sprint(r.Fields[day]), s.Now()); ok && at.Equal(days[len(days)-1]) && fold.Same(fmt.Sprint(r.Fields[t.Title]), title) {
			latest = r
		}
	}
	s.offerOnce("again:"+t.Name+":"+fold.Key(title), Question{
		Ask:    fmt.Sprintf("Make “%s” come back %s on its own?", title, words),
		Detail: fmt.Sprintf("You have made this %s %d times, %s. It would be due again each time without you making it.", schema.Words(t.Name), len(days), apart),
		Yes:    "Make it come back", No: "Not now",
	}, map[string]any{"tool": "update_record", "type": t.Name, "id": latest.ID, "fields": map[string]any{repeat: words}})
}

// repeatField is the field a type keeps how often it comes back in.
func repeatField(t *schema.Type) string {
	for _, f := range t.Fields {
		if f.Type == "repeat" && !f.Hidden && !f.ReadOnly {
			return f.Name
		}
	}
	return ""
}
