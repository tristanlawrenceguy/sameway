package chat_test

import (
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// Lists that show the same records under different names are said
// together in Layout now, once, with one question to ask for all that go;
// a list with another filter, or the same records another way (a board),
// is not one of them.
func TestListsOfTheSameRecordsAreSaidTogether(t *testing.T) {
	t.Parallel()
	svc := newFullService(t)
	put := func(component string, props map[string]any) string {
		t.Helper()
		b, err := svc.Store.Create(records.BlockType, map[string]any{"component": component, "props": props, "canvas": ""})
		if err != nil {
			t.Fatal(err)
		}
		return b.ID
	}
	todo := put("collection", map[string]any{"type": "task", "label": "To do", "where": []any{"done=false"}})
	open := put("collection", map[string]any{"type": "task", "label": "All open tasks", "where": []any{"done=false"}, "order": "due", "limit": 8})
	school := put("collection", map[string]any{"type": "task", "label": "School", "where": []any{"done=false", "tags=school"}})
	board := put("collection", map[string]any{"type": "task", "label": "Board", "where": []any{"done=false"}, "as": "board"})
	notes := put("collection", map[string]any{"type": "note", "label": "Notes"})

	now := svc.LayoutNow("")
	want := "block " + open + " (\"All open tasks\" collection) show the same records as block " + todo + " (\"To do\" collection), tasks where done=false, under another name: one is enough unless the person uses them apart; propose taking away all but one, and say which stays"
	if strings.Count(now, want) != 1 {
		t.Errorf("Layout now says the two lists of open tasks together, once:\n%s", now)
	}
	if strings.Count(now, "show the same records as") != 1 {
		t.Errorf("only they are said to show the same:\n%s", now)
	}
	for _, id := range []string{school, board, notes} {
		if strings.Contains(now, "block "+id) {
			t.Errorf("block %s shows something else and is not said:\n%s", id, now)
		}
	}
	if strings.Count(now, "all of them in one propose_change (tool remove_component with ids)") != 1 {
		t.Errorf("how to ask is said once: one question for all that go:\n%s", now)
	}
}
