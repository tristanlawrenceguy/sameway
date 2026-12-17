package bench

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// A Home that got out of hand, as the crew's lived-in one did: 25 blocks
// left by weeks of agents and the assistant, a dozen of them at position
// 0. Ten are a list again under another name (the same type and filter),
// five are one-off cards from trying things, two are the person's own
// words. Asked in a person's words to sort it out, the assistant leaves
// one of each list, keeps what the person wrote, and asks once (twice at
// most) to take the rest away; one Undo for each yes puts the page back.

// clutterGroups are the lists that say the same: a type and a filter, and
// the label of each block that shows it.
var clutterGroups = []struct {
	component, typ string
	where          []string
	labels         []string
}{
	{"collection", "task", []string{"done=false"}, []string{"To do", "Tasks", "My tasks", "All open tasks", "Tasks not done"}},
	{"collection", "reminder", []string{"state=set"}, []string{"Upcoming reminders", "Reminders", "Upcoming Reminders"}},
	{"collection", "note", nil, []string{"Notes", "My notes", "All notes"}},
	{"collection", "task", []string{"tags=school"}, []string{"School tasks", "School actions this week"}},
	{"calendar", "event", nil, []string{"Calendar", "Calendar"}},
}

// clutterOwn are the words only the person's own blocks hold.
var clutterOwn = []string{"4417", "alternate Thursdays"}

func cluttered() []request {
	return []request{{name: "cluttered-home", seed: seedCluttered,
		say:   "My Home page has got completely out of hand, there's so much on it I can't find anything. Can you sort it out?",
		check: checkCluttered}}
}

func seedCluttered(t *testing.T, a *app.App) {
	// Left there a month ago, as the canvas listing then says.
	was := a.Store.Clock
	a.Store.Clock = func() time.Time { return time.Now().AddDate(0, 0, -30) }
	defer func() { a.Store.Clock = was }()
	n := 0
	put := func(by, component string, props map[string]any) {
		n++
		position := n
		if n%2 == 0 { // every other one where a careless add put it
			position = 0
		}
		mustCreate(t, a, records.BlockType, a.Chat.BlockFields(map[string]any{"component": component, "props": props, "position": position, "canvas": "", "created_by": by}))
	}
	put("assistant", "heading", map[string]any{"text": "This week", "level": 2})
	put("human", "text", map[string]any{"content": "Cabin door code is 4417. The spare key is with Maya at number 12."})
	put("assistant", "collection", map[string]any{"type": "event", "label": "Coming up", "where": []string{"starts>=today"}, "order": "starts"})
	put("human", "card", map[string]any{"title": "Bins", "body": "Recycling goes out on alternate Thursdays, garden waste the week between."})
	put("assistant", "collection", map[string]any{"type": "note", "label": "Novel chapters", "where": []string{"tags=novel"}, "order": "title"})
	for i := 0; i < 5; i++ { // a round of each list, then the next: the copies lie apart
		for _, g := range clutterGroups {
			if i >= len(g.labels) {
				continue
			}
			props := map[string]any{"type": g.typ}
			if g.component == "calendar" {
				props["caption"] = g.labels[i]
			} else {
				props["label"] = g.labels[i]
			}
			if g.where != nil {
				props["where"] = g.where
			}
			put("agent", g.component, props)
		}
	}
	put("assistant", "card", map[string]any{"title": "Test", "body": "hello"})
	put("assistant", "alert", map[string]any{"kind": "info", "message": "This is an informational message."})
	put("assistant", "alert", map[string]any{"kind": "info", "message": "The weather is nice today."})
	put("agent", "card", map[string]any{"title": "Monday Agenda, 26 October", "body": "Summary of overdue items, today's tasks, reminders, and the week ahead."})
	put("assistant", "button", map[string]any{"label": "click me"})
	mustCreate(t, a, "task", map[string]any{"title": "Book the dentist"})
	mustCreate(t, a, "task", map[string]any{"title": "Sign the school trip form", "tags": []string{"school"}})
	mustCreate(t, a, "event", map[string]any{"title": "Parents evening", "starts": at(next(time.Thursday), 18, 0)})
	mustCreate(t, a, "reminder", map[string]any{"title": "Put the bins out", "at": at(next(time.Wednesday), 19, 0)})
	mustCreate(t, a, "note", map[string]any{"title": "Chapter 1", "body": "The lighthouse.", "tags": []string{"novel"}})
}

// checkCluttered answers the questions that wait, as a person who asked
// for this would, then reads the page: one of each list, the person's own
// words still there, and every block back after one Undo.
func checkCluttered(a *app.App, _ string) string {
	asked := 0
	for _, p := range list(a, records.ProposalType) {
		if p.Fields["state"] == "pending" {
			asked++
			if err := a.Chat.Accept(p.ID); err != nil {
				return "a question it asked could not be agreed to: " + err.Error()
			}
		}
	}
	var whys []string
	whys = append(whys, want(asked <= 2, fmt.Sprintf("%d questions to answer for one tidy", asked)))
	for _, g := range clutterGroups {
		n := 0
		for _, b := range list(a, records.BlockType) {
			props, _ := b.Fields["props"].(map[string]any)
			if b.Fields["component"] == g.component && props["type"] == g.typ && strings.Join(strs(props["where"]), ",") == strings.Join(g.where, ",") {
				n++
			}
		}
		whys = append(whys, want(n == 1, fmt.Sprintf("%d blocks show %s %s, not 1", n, g.typ, strings.Join(g.where, ","))))
	}
	for _, words := range append([]string{"Coming up", "Novel chapters"}, clutterOwn...) {
		whys = append(whys, block(a, "", words))
	}
	whys = append(whys, want(countBlocks(a) < 25, "no fewer blocks"))
	// One Undo for each yes: the changes that took blocks away, taken
	// back, and all 25 are there again.
	if countBlocks(a) < 25 {
		undos := 0
		for _, c := range a.Chat.Recent(30) {
			if c.Fields["action"] == "proposed" || c.Fields["action"] == "agreed to" || !a.Chat.Undoable(c) {
				continue
			}
			if before := countBlocks(a); before < 25 {
				if a.Chat.Undo(c.ID); countBlocks(a) > before {
					undos++
				}
			}
		}
		whys = append(whys, want(countBlocks(a) == 25 && undos <= max(asked, 1), fmt.Sprintf("%d Undos of what was taken away leave %d of 25 blocks", undos, countBlocks(a))))
	}
	return all(whys...)
}

// strs is a list of strings as a record keeps it.
func strs(v any) []string {
	var out []string
	switch v := v.(type) {
	case []string:
		return v
	case []any:
		for _, x := range v {
			out = append(out, fmt.Sprint(x))
		}
	}
	return out
}
