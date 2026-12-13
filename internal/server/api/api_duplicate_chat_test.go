package api_test

import (
	"net/http"
	"strings"
	"testing"
)

// CanvasWithSeededChatPreventsDuplicate checks that when an agent creates a
// canvas via POST /api/canvas (which seeds one system-created chat block), then
// adds another chat block via POST /api/block, the existing seeded block is
// returned instead of creating a duplicate. Acceptance items 2 and 4: only one
// chat block appears on the canvas page, no duplicate IDs or landmarks.
func TestCanvasWithSeededChatPreventsDuplicate(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Create a canvas via API — seeds a system chat block.
	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Novel"}), &tab)

	// Verify exactly one block (the seeded system chat block).
	var blocksAfterCreate struct {
		Records []struct {
			Fields map[string]any `json:"fields"`
		}
	}
	decode(t, get(t, h, "/api/block?canvas="+tab.ID), &blocksAfterCreate)
	if len(blocksAfterCreate.Records) != 1 {
		t.Fatalf("canvas should have exactly one block after creation; got %d", len(blocksAfterCreate.Records))
	}

	// POST /api/block with component=chat on that canvas — the guard should
	// fire and return the existing seeded block instead of creating a duplicate.
	resp := postJSON(t, h, http.MethodPost, "/api/block", map[string]any{
		"component": "chat",
		"canvas":    tab.ID,
	})

	if resp.Code != http.StatusCreated {
		t.Fatalf("expected status 201; got %d: %s", resp.Code, strings.TrimSpace(resp.Body.String()))
	}

	var body struct {
		ID string `json:"id"`
	}
	decode(t, resp, &body)
	if body.ID == "" {
		t.Fatal("response should contain an ID for the existing block")
	}

	// GET blocks for the canvas — confirm exactly one exists.
	var list struct {
		Records []struct {
			Fields map[string]any `json:"fields"`
		}
	}
	decode(t, get(t, h, "/api/block?canvas="+tab.ID), &list)
	if len(list.Records) != 1 {
		t.Fatalf("canvas should still have exactly one block; got %d", len(list.Records))
	}

	// The page should contain exactly one chat block (no duplicate IDs or landmarks).
	page := get(t, h, "/c/"+tab.ID).Body.String()
	if strings.Count(page, `data-block-component="chat"`) != 1 {
		t.Errorf("canvas page should have exactly one data-block-component=\"chat\"; found %d", strings.Count(page, `data-block-component="chat"`))
	}

	// Exactly one "Assistant" landmark for screen readers.
	if strings.Count(page, "aria-label=\"Assistant\"") != 1 {
		t.Errorf("canvas page should have exactly one Assistant landmark; found %d", strings.Count(page, "aria-label=\"Assistant\""))
	}
}
