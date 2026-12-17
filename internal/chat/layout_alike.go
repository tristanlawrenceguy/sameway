package chat

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// The same list under another name. A Home of 118 blocks held "All open
// tasks", "Tasks not done, sorted by due date" and "Overdue and due this
// week", each a list of the tasks not done, and three lists of the
// reminders that are set: weeks of agents each adding their own. Only a
// block with the very same props was said to repeat another, so asked to
// sort the page out, a model saw nothing wrong with five lists of the same
// tasks and left all five (bench cluttered-home, 0 of 6). Blocks that show
// the same records, whatever each is called and however it orders them,
// are said together, once, so the model can keep one and ask about the
// rest.

// alikeApart are the props that name a block or shape what it shows
// without changing which records those are.
var alikeApart = map[string]bool{"label": true, "caption": true, "title": true, "order": true, "show": true, "limit": true, "detail": true, "upcoming": true, "month": true, "today": true}

// alikeKey is what a block of records shows, without what it is called:
// its component and its props beside alikeApart, the filter in any order.
// "" for a block that shows no type of record.
func alikeKey(b *store.Record) string {
	props, _ := b.Fields["props"].(map[string]any)
	if t, _ := props["type"].(string); t == "" {
		return ""
	}
	what := map[string]any{}
	for k, v := range props {
		if !alikeApart[k] {
			what[k] = v
		}
	}
	if where := wordsIn(props["where"]); len(where) > 0 {
		sort.Strings(where)
		what["where"] = where
	}
	raw, _ := json.Marshal(what)
	return fmt.Sprint(b.Fields["component"]) + string(raw)
}

// alikeProblems are Layout now's lines for blocks that show the same
// records under different names, one line for each set of them: the later
// ones, then the first, apart, since a model given all five in one list
// asked to take all five and kept none. A block
// already said (it cannot be shown, or is another block over again) is
// left out.
func alikeProblems(recs []*store.Record, bad map[string]string) []string {
	sets := map[string][]*store.Record{}
	var order []string
	for _, b := range recs {
		key := alikeKey(b)
		if _, said := bad[b.ID]; said || key == "" {
			continue
		}
		if sets[key] == nil {
			order = append(order, key)
		}
		sets[key] = append(sets[key], b)
	}
	var out []string
	for _, key := range order {
		set := sets[key]
		if len(set) < 2 {
			continue
		}
		var names []string
		for _, b := range set[1:] {
			names = append(names, b.ID+" ("+placedOf(b).called()+")")
		}
		p := placedOf(set[0])
		which := "all the " + schema.Plural(p.shows())
		if where := wordsIn(p.props["where"]); len(where) > 0 {
			which = schema.Plural(p.shows()) + " where " + strings.Join(where, " and ")
		}
		noun := "block"
		if len(names) > 1 {
			noun = "blocks"
		}
		out = append(out, fmt.Sprintf("%s %s show the same records as block %s (%s), %s, under another name: one is enough unless the person uses them apart; propose taking away all but one, and say which stays",
			noun, schema.AndNames(names), set[0].ID, p.called(), which))
	}
	return out
}
