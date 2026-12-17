package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// An agent that adds a conversation to a tab that has one, Home or a new
// tab, alone or in a list, is told so with the block that is there, and
// nothing is written: the page keeps its one Assistant. The rule itself
// is the records' (records/block_rules.go); this is what an agent hears.
func TestAgentAddingASecondConversationIsTold(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	get(t, h, "/") // Home opened: it has its conversation
	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Novel"}), &tab)
	before, _ := a.Store.List("block", store.ListOptions{})

	for _, canvas := range []string{"", tab.ID} {
		chat := map[string]any{"component": "chat", "canvas": canvas}
		one := postJSON(t, h, http.MethodPost, "/api/block", chat)
		list := postJSON(t, h, http.MethodPost, "/api/block", []any{
			map[string]any{"component": "heading", "props": map[string]any{"text": "Chapters"}, "canvas": canvas}, chat})
		if one.Code != http.StatusUnprocessableEntity || list.Code != http.StatusUnprocessableEntity {
			t.Errorf("canvas %q: refused as invalid: %d %d", canvas, one.Code, list.Code)
		}
		if !strings.Contains(one.Body.String(), "already has its conversation, block ") || !strings.Contains(list.Body.String(), "[1].component") {
			t.Errorf("canvas %q: says which block is there, and in a list which one was refused:\n%s\n%s", canvas, one.Body, list.Body)
		}
	}
	if after, _ := a.Store.List("block", store.ListOptions{}); len(after) != len(before) {
		t.Errorf("nothing written, the heading beside the refused one neither: %d blocks, were %d", len(after), len(before))
	}
	page := get(t, h, "/c/"+tab.ID).Body.String()
	if n := strings.Count(page, `data-block-component="chat"`); n != 1 {
		t.Errorf("the tab shows one conversation: %d", n)
	}
}

// Props sent as text holding an object are read and checked as the
// object; text that holds none is refused for what it is, not as props
// that are missing.
func TestBlockPropsSentAsText(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	var made struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/block", map[string]any{"component": "link", "props": `{"href": "/t/task", "label": "Tasks"}`}), &made)
	rec, err := a.Store.Get("block", made.ID)
	if err != nil {
		t.Fatal(err)
	}
	if props, _ := rec.Fields["props"].(map[string]any); props["label"] != "Tasks" {
		t.Errorf("kept as an object: %#v", rec.Fields["props"])
	}
	res := postJSON(t, h, http.MethodPost, "/api/block", map[string]any{"component": "search", "props": 5})
	if res.Code != http.StatusUnprocessableEntity || !strings.Contains(res.Body.String(), "props: must be an object") {
		t.Errorf("a number is refused, and why is said: %d %s", res.Code, res.Body)
	}
}
