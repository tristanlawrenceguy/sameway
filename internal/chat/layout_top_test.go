package chat_test

import (
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// A block asked for at the top is the first thing on its tab, however
// many were put at the top before it; the assistant is told which tab it
// went on and how far down; and the link to it goes to where it sits.
func TestABlockAtTheTopIsFirstAndSaidWhereItIs(t *testing.T) {
	t.Parallel()
	svc := newFullService(t)
	for _, text := range []string{"One", "Two", "Three"} {
		svc.Call("add_component", []byte(`{"component":"heading","props":{"text":"`+text+`"},"position":0}`))
	}
	blocks, _ := svc.Store.List(records.BlockType, store.ListOptions{OrderBy: "position"})
	on := records.OnCanvas(blocks, "")
	if props, _ := on[0].Fields["props"].(map[string]any); len(on) < 3 || props["text"] != "Three" {
		t.Fatalf("the last one put at the top is first: %v", on[0].Fields)
	}
	out, _ := svc.Call("add_component", []byte(`{"component":"heading","props":{"text":"Four"},"position":0}`))
	if !strings.Contains(out, "on Home, at the top of ") {
		t.Errorf("the assistant is told where it went: %s", out)
	}
	out, _ = svc.Call("add_component", []byte(`{"component":"heading","props":{"text":"Last"}}`))
	if !strings.Contains(out, " from the top") {
		t.Errorf("one added with no position is said to be further down: %s", out)
	}
	if got := records.BlockPlace("", "abc"); got != "/#block-abc" {
		t.Errorf("a block on Home is linked to where it sits: %s", got)
	}
	if got := records.BlockPlace("tab1", "abc"); got != "/c/tab1#block-abc" {
		t.Errorf("a block on a tab is linked to where it sits: %s", got)
	}
}
