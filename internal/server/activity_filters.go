package server

import (
	stdcmp "cmp"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// blockComponents is the set of canvas implementation details that a person
// would never use to describe their records. They are excluded from the What
// filter dropdown so the Activity page shows only user-friendly categories.
var blockComponents = map[string]bool{
	"chart": true, "tracker": true, "clock": true, "collection": true,
	"calendar": true, "text": true, "record": true,
	"filters": true, "chat": true, "table": true,
	"heading": true, "card": true, "alert": true, "list": true,
	"button": true, "link": true, "badge": true, "status": true,
	"search": true,
}

// hiddenKinds are targets excluded from the dropdown but still valid for
// ?kind= URL-parameter filtering (bookmark compatibility). They have no
// label so they never appear as options, but their values are recognized.
var hiddenKinds = map[string]bool{
	"conversation": true, "entry": true, "field": true, "type": true, "action": true,
	"settings": true, "other": true,
}

// The activity log narrowed: who made a change, what it was to, and when,
// chosen together and applied at once (the filters component as a form).
// The choices are made from the log itself, only people and kinds that
// are in it, and live in the address (?who=assistant&kind=task&when=week),
// so the page needs no script and a narrowed log is a link.

// activityParams are the log's own address fields; page is left out when
// the choices change, since page 3 of one log is not page 3 of another.
var activityParams = []string{"who", "kind", "when"}

// activityPageSize is how many changes one page of the log shows.
const activityPageSize = 200

// logChoice is one thing a change can be narrowed by, and what it is
// called: you, the assistant, Sam; tasks, cards; today.
type logChoice struct{ value, label string }

// whoOf is who made a change: you, the assistant, the system, an agent
// by its name, or another person by the name the person component shows them by. Another person's
// value is a short fingerprint of their login, so the address says who
// without carrying an email.
func (s *Server) whoOf(e *store.Record) logChoice {
	switch actor, _ := e.Fields["actor"].(string); actor {
	case "assistant":
		return logChoice{"assistant", "Assistant"}
	case "system":
		return logChoice{"system", "System"}
	case records.ActorAgent:
		// An agent outside Sameway, by the name it gave or its program's.
		name, _ := e.Fields["by"].(string)
		label := stdcmp.Or(name, "Assistant")
		if records.MachineName(label) {
			label = "Assistant"
		}
		sum := sha256.Sum256([]byte(label))
		return logChoice{"a-" + hex.EncodeToString(sum[:4]), label}
	case "human", "":
		name, _ := s.whoDid(e)
		if name == "" {
			return logChoice{"you", "You"}
		}
		login, _ := e.Fields["by_login"].(string)
		by, _ := e.Fields["by"].(string)
		sum := sha256.Sum256([]byte(strings.ToLower(stdcmp.Or(login, by))))
		return logChoice{"p-" + hex.EncodeToString(sum[:4]), name}
	default:
		return logChoice{actor, capitalize(actor)}
	}
}

// kindOf is what a change was to: a kind of record or block by its plural,
// an internal type (excluded from the dropdown), or something else.
// Block component names and internal types return empty labels so they are
// excluded from the What filter dropdown but still included in results when
// no kind filter is active.
func kindOf(e *store.Record) logChoice {
	target, _ := e.Fields["target"].(string)
	switch {
	case strings.HasPrefix(target, "ui.") || strings.HasPrefix(target, "llm."):
		return logChoice{"settings", ""}
	case target == "":
		return logChoice{"other", ""}
	case target == records.CanvasType:
		return logChoice{target, "Tabs"}
	case target == records.BlockType || blockComponents[target]:
		return logChoice{}
	case target == "conversation" || target == "entry" ||
		target == "field" || target == "type" || target == "action":
		return logChoice{target, ""}
	}
	return logChoice{target, targetLabel(target)}
}

// targetLabel produces a human-readable label for an activity type key.
// Single-word names are pluralized (task → Tasks). Compound/underscore
// names get Title Case from DisplayName, which handles underscores and
// capitalizes each word properly. Plural is applied when possible but
// compound names with words ending in "ss" may appear singular because
// the general Plural function treats any string ending in "s" as already plural.
func targetLabel(target string) string {
	// Strip display-ending suffixes so the label is what a person says.
	isTemplate := strings.HasSuffix(target, "_template")
	if isTemplate {
		target = strings.TrimSuffix(target, "_template")
	}
	w := schema.Words(target)
	p := schema.Plural(w)
	// Template types use sentence case (capitalize first word only), matching
	// the list page heading; other types keep Title Case via DisplayName.
	if isTemplate {
		return capitalize(p)
	}
	return schema.DisplayName(p)
}

// whenSince is how far back a time a log is narrowed to goes: the start
// of today, or of the day six days before it, for the last 7 days.
func whenSince(when string, now time.Time) (time.Time, bool) {
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	switch when {
	case "today":
		return today, true
	case "week":
		return today.AddDate(0, 0, -6), true
	}
	return time.Time{}, false
}

// logFilter is what the address picked, checked against what the log
// offers: a value it does not offer counts as not picked.
type logFilter struct{ who, kind, when string }

func (f logFilter) active() bool { return f.who != "" || f.kind != "" || f.when != "" }

// narrowLog reads the choices from the address, keeps the changes that
// meet all of them, and fills the filters component's props: the selects
// made from what is in the log, how many match in words, what is shown
// and the way back to all of it.
func (s *Server) narrowLog(all []*store.Record, q url.Values, now time.Time) ([]*store.Record, map[string]any, logFilter) {
	var whos, kinds []logChoice
	seen := map[string]bool{}
	for _, e := range all {
		if w := s.whoOf(e); !seen["who:"+w.value] {
			seen["who:"+w.value] = true
			whos = append(whos, w)
		}
		if k := kindOf(e); !strings.HasPrefix(k.value, "test_") && k.label != "" && !seen["kind:"+k.value] {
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
	whens := []logChoice{{"today", "Today"}, {"week", "Last 7 days"}}

	pick := func(name string, opts []logChoice) string {
		v := q.Get(name)
		for _, o := range opts {
			if o.value == v {
				return v
			}
		}
		return ""
	}

	kp := q.Get("kind")
	var f logFilter
	f.kind = pick("kind", kinds)
	if f.kind == "" && kp != "" && (hiddenKinds[kp] || strings.HasPrefix(kp, "test_")) {
		f.kind = kp
	}
	f.who = pick("who", whos)
	f.when = pick("when", whens)
	since, dated := whenSince(f.when, now)
	var out []*store.Record
	for _, e := range all {
		if f.who != "" && s.whoOf(e).value != f.who || f.kind != "" && kindOf(e).value != f.kind || dated && e.CreatedAt.Before(since) {
			continue
		}
		out = append(out, e)
	}

	var said []string
	sel := func(id, name, label, anyLabel, picked string, opts []logChoice, say func(logChoice) string) map[string]any {
		options := []any{map[string]any{"value": "", "label": anyLabel, "selected": picked == ""}}
		for _, o := range opts {
			options = append(options, map[string]any{"value": o.value, "label": o.label, "selected": o.value == picked})
			if o.value == picked {
				said = append(said, say(o))
			}
		}
		return map[string]any{"id": id, "name": name, "label": label, "options": options}
	}
	choices := []any{
		sel("activity-who", "who", "Who", "Anyone", f.who, whos, whoSay),
		sel("activity-kind", "kind", "What", "Anything", f.kind, kinds, kindSay),
		sel("activity-when", "when", "When", "Any time", f.when, whens, whenSay),
	}
	// The page's other address fields, but not the page number: a new
	// narrowing starts at its first page.
	keep := url.Values{}
	for name, vals := range q {
		if name != "page" && !slices.Contains(activityParams, name) {
			keep[name] = vals
		}
	}
	var hidden []any
	for _, name := range slices.Sorted(maps.Keys(keep)) {
		for _, v := range keep[name] {
			hidden = append(hidden, map[string]any{"name": name, "value": v})
		}
	}
	props := map[string]any{
		"shape": "form", "label": "Show", "action": "/activity", "choices": choices,
		"count": changesWords(len(out)),
	}
	if hidden != nil {
		props["keep"] = hidden
	}
	if f.active() {
		reset := "/activity"
		if len(keep) > 0 {
			reset += "?" + keep.Encode()
		}
		s := strings.Join(said, ", ")
		if s == "" && f.kind != "" {
			s = "to " + strings.ToLower(schema.DisplayName(schema.Plural(f.kind)))
		}
		props["showing"], props["reset"] = s, reset
	}
	return out, props, f
}

// whoSay formats a "who" choice for the saying text.
func whoSay(o logChoice) string {
	if o.value == "you" {
		return "by you"
	}
	if o.value == "assistant" || o.value == "system" {
		return "by the " + strings.ToLower(o.label)
	}
	return "by " + o.label
}

// kindSay formats a "kind" choice for the saying text.
func kindSay(o logChoice) string {
	if o.value == "other" || o.value == "settings" {
		return strings.ToLower(o.label)
	}
	return "to " + strings.ToLower(o.label)
}

// whenSay formats a "when" choice for the saying text.
func whenSay(o logChoice) string {
	if o.value == "today" {
		return "today"
	}
	return "in the last 7 days"
}

// changesWords says how many changes: 1 change, 12 changes, none.
func changesWords(n int) string {
	if n == 0 {
		return ""
	}
	return schema.Count(n, "change")
}
