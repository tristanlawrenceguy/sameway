package records_test

import (
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// A tab has one conversation, whoever adds the second and whichever way:
// the rule is where every change is applied, not in each way in. Another
// tab has its own, and one put back by undo is let be.
func TestATabHasOneConversation(t *testing.T) {
	t.Parallel()
	b := newBook(t)
	chat := func(canvas, by string) error {
		_, _, err := records.Write(b.Store, "created", records.BlockType, "", map[string]any{"component": "chat", "canvas": canvas, "created_by": by})
		return err
	}
	if err := chat("", "human"); err != nil {
		t.Fatalf("the first on Home: %v", err)
	}
	first, _ := b.Store.List(records.BlockType, store.ListOptions{})
	for _, by := range []string{"agent", "system"} {
		if err := chat("", by); err == nil || !strings.Contains(err.Error(), first[0].ID) {
			t.Errorf("a second on Home by %s is refused, naming the one there: %v", by, err)
		}
	}
	if err := chat("garden", "agent"); err != nil {
		t.Errorf("another tab has its own: %v", err)
	}
	// Removed and put back: the same block, under its id.
	done, err := b.Apply(records.Op{Type: records.BlockType, ID: first[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Apply(records.Op{Type: records.BlockType, ID: first[0].ID, After: done[0].Before}); err != nil {
		t.Errorf("the conversation put back: %v", err)
	}
	if all, _ := b.Store.List(records.BlockType, store.ListOptions{}); len(all) != 2 {
		t.Errorf("one on Home and one on the other tab: %d blocks", len(all))
	}
}

// A block's props are kept as an object and nothing else. Text that
// holds one is read once, when written; text wrapped twice, a number and
// a list are refused, new or changed, so no reader meets them.
func TestBlockPropsAreKeptAsAnObject(t *testing.T) {
	t.Parallel()
	b := newBook(t)
	write := func(id string, props any) (*store.Record, error) {
		action, fields := "updated", map[string]any{"props": props}
		if id == "" {
			action, fields["component"] = "created", "link"
		}
		rec, _, err := records.Write(b.Store, action, records.BlockType, id, fields)
		return rec, err
	}
	var id string
	for _, props := range []any{map[string]any{"label": "Tasks"}, `{"label": "Tasks"}`, map[string]string{"label": "Tasks"}} {
		rec, err := write("", props)
		if err != nil {
			t.Fatalf("%#v: %v", props, err)
		}
		if got, _ := rec.Fields["props"].(map[string]any); got["label"] != "Tasks" {
			t.Errorf("%#v is kept as an object: %#v", props, rec.Fields["props"])
		}
		id = rec.ID
	}
	for _, props := range []any{`"{\"label\": \"Tasks\"}"`, "Tasks", 5, []any{"Tasks"}} {
		for _, to := range []string{"", id} {
			if _, err := write(to, props); err == nil || !strings.Contains(err.Error(), "props: must be an object") {
				t.Errorf("%#v (block %q) is refused, and why is said: %v", props, to, err)
			}
		}
	}
	if got, _ := b.Store.Get(records.BlockType, id); got.Fields["props"].(map[string]any)["label"] != "Tasks" {
		t.Errorf("a refused change leaves the props as they were: %#v", got.Fields["props"])
	}
	if rec, err := write(id, nil); err != nil || rec.Fields["props"] != nil {
		t.Errorf("no props at all is still allowed: %v %#v", err, rec.Fields["props"])
	}
}
