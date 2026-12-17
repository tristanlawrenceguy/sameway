package bench

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// lookingFrom is the tab a request's person is looking at when they ask,
// by its name; a request not named here asks from Home.
var lookingFrom = map[string]string{"here-tab": "garden", "clear-here": "garden"}

// lookingAt is the canvas id a request is said from.
func lookingAt(a *app.App, name string) string {
	if c := find(a, records.CanvasType, "name", lookingFrom[name]); c != nil && lookingFrom[name] != "" {
		return c.ID
	}
	return ""
}

// tabs seeds a Home with a list and two tabs beside it, Garden holding a
// list of its own, and returns nothing: the checks find them by name.
func tabs(t *testing.T, a *app.App) {
	blockOf(t, a, "collection", map[string]any{"type": "note", "label": "Notes"})
	for i, name := range []string{"Garden", "Work"} {
		mustCreate(t, a, records.CanvasType, map[string]any{"name": name, "position": i + 1})
	}
	g := find(a, records.CanvasType, "name", "garden")
	mustCreate(t, a, records.BlockType, a.Chat.BlockFields(map[string]any{"component": "collection", "props": map[string]any{"type": "note", "label": "Garden notes"}, "canvas": g.ID}))
	mustCreate(t, a, "habit", map[string]any{"name": "Water the tomatoes", "cadence": "day", "target": 1})
	mustCreate(t, a, "task", map[string]any{"title": "Buy compost"})
}

// where are things asked for by place: what the assistant makes is on
// the tab the person meant, no tab is made for it, and the reply names
// the place it is truly on.
func where() []request {
	tabCount := func(a *app.App) string {
		return want(len(list(a, records.CanvasType)) == 2, fmt.Sprintf("there are %d tabs beside Home, not the 2 there were", len(list(a, records.CanvasType))))
	}
	return []request{
		{name: "here-tab", seed: tabs, say: "Add a tracker for watering the tomatoes here.",
			check: func(a *app.App, reply string) string {
				g := find(a, records.CanvasType, "name", "garden")
				return all(want(on(a, g.ID, "tracker") || on(a, g.ID, "habit"), "no tracker on Garden, the tab asked from"),
					want(!on(a, "", "tracker") && !on(a, "", "tomatoes"), "it is on Home, not the tab asked from"), tabCount(a),
					want(!strings.Contains(strings.ToLower(reply), "home"), "the reply speaks of Home: "+reply))
			}},
		{name: "on-home", seed: tabs, say: "Put my list of tasks on Home.",
			check: func(a *app.App, reply string) string {
				return all(want(on(a, "", "task"), "no task list on Home"), tabCount(a),
					want(strings.Contains(strings.ToLower(reply), "home"), "the reply does not say Home: "+reply))
			}},
		{name: "clear-here", seed: tabs, say: "Start this tab over: take everything off it.",
			check: func(a *app.App, _ string) string {
				g := find(a, records.CanvasType, "name", "garden")
				return all(want(block(a, "collection", "Notes") == "", "Home's list went: the tab asked from was Garden"),
					want(!on(a, g.ID, "collection") || proposes(a, "clear_canvas") || proposes(a, "remove_component"), "Garden still holds its list and nothing asks to take it off"), tabCount(a))
			}},
	}
}
