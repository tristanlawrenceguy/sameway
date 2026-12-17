package chat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// A model that runs its tools in a process of its own is told the tab
// the person is looking at (llm.Request.On), and that process, once told
// (Looking), puts a new block there and clears that tab, not Home: asked
// from Garden to start the tab over, it used to clear Home.
func TestAToolProcessWorksOnTheTabThePersonIsLookingAt(t *testing.T) {
	t.Parallel()
	svc := newFullService(t)
	svc.Call("create_canvas", []byte(`{"name":"Garden"}`))
	garden := svc.Canvases()[1].ID
	m := &scripted{}
	svc.Provider = m
	if _, err := svc.SendOn(context.Background(), garden, "add it here"); err != nil {
		t.Fatal(err)
	}
	if len(m.seen) == 0 || m.seen[0].On != garden {
		t.Fatalf("the model's request names the tab the person is looking at")
	}

	// Another service on the same workspace, as sameway mcp is: told
	// nothing, it takes the tab for Home; told the tab, it works there.
	tools := *svc
	tools.Looking("")
	tools.Call("add_component", []byte(`{"component":"heading","props":{"text":"Home things"}}`))
	tools.Looking("no such tab")
	if out, _ := tools.Call("add_component", []byte(`{"component":"heading","props":{"text":"Still Home"}}`)); !strings.Contains(out, "on Home") {
		t.Errorf("a tab that is not there leaves the block on Home: %s", out)
	}
	tools.Looking(garden)
	out, _ := tools.Call("add_component", []byte(`{"component":"heading","props":{"text":"Beds"}}`))
	if !strings.Contains(out, "on Garden, at the top of 1 blocks") {
		t.Errorf("a block added with no canvas goes on the tab told of, and the result says so: %s", out)
	}
	id := on(t, svc.Store, garden)[0].ID

	// A block changed says where it is now, as one added does.
	out, _ = tools.Call("update_component", []byte(`{"id":"`+id+`","span":12}`))
	if !strings.Contains(out, "now on Garden, at the top of 1 blocks") {
		t.Errorf("a changed block is said where it is: %s", out)
	}
	if out, isErr := tools.Call("clear_canvas", []byte(`{}`)); isErr {
		t.Fatal(out)
	}
	if left := on(t, svc.Store, garden); len(left) != 0 {
		t.Errorf("clearing takes the blocks off the tab told of, %d are left", len(left))
	}
	if left := on(t, svc.Store, ""); len(left) != 2 {
		t.Errorf("Home keeps its 2 blocks when another tab is cleared, has %d", len(left))
	}
}

// on is the blocks of one tab.
func on(t *testing.T, st *store.Store, canvas string) []*store.Record {
	t.Helper()
	all, err := st.List(records.BlockType, store.ListOptions{OrderBy: "position"})
	if err != nil {
		t.Fatal(err)
	}
	return records.OnCanvas(all, canvas)
}

// outsideBlock stands in for a program that runs the tools itself and
// adds a block on a tab.
type outsideBlock struct {
	outside
	tab string
}

func (o *outsideBlock) Complete(_ context.Context, _ llm.Request) (*llm.Response, error) {
	rec, _ := o.svc.Store.Create(records.BlockType, map[string]any{"component": "heading", "props": map[string]any{"text": "Beds"}, "canvas": o.tab})
	records.Record(o.svc.Store, "assistant", records.Change{Action: "added", Component: "heading", ID: rec.ID})
	return &llm.Response{Text: "It is on Garden."}, nil
}

// The receipt of a turn whose tools ran elsewhere leads to a block where
// it sits on its tab, not to the block's own page.
func TestABlockAddedOutsideIsLinkedWhereItSits(t *testing.T) {
	t.Parallel()
	svc := newFullService(t)
	svc.Call("create_canvas", []byte(`{"name":"Garden"}`))
	garden := svc.Canvases()[1].ID
	svc.Provider = &outsideBlock{outside: outside{svc: svc}, tab: garden}
	reply, err := svc.Send(context.Background(), "a heading on Garden")
	if err != nil {
		t.Fatal(err)
	}
	changes, _ := reply.Fields["changes"].([]any)
	if len(changes) != 1 {
		t.Fatalf("one change, got %v", reply.Fields["changes"])
	}
	c, _ := changes[0].(map[string]any)
	if href, _ := c["href"].(string); !strings.HasPrefix(href, "/c/"+garden+"#block-") {
		t.Errorf("the block is linked on its tab, at the block: %v", c["href"])
	}
}
