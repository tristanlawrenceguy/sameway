package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// BatchPostChatBlockReturnsExistingGuard checks that when an agent creates a
// canvas via POST /api/canvas (which seeds one system-created chat block), then
// sends a batch POST /api/block with [{component: "chat", canvas: "<id>"}], the
// existing seeded block is returned instead of creating a duplicate. Acceptance
// items 1, 2 and 3: status 201, same block ID returned, exactly one chat block
// on the canvas after the call.
func TestBatchPostChatBlockReturnsExistingGuard(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Create a canvas via API — seeds a system chat block.
	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Novel"}), &tab)

	// Capture the existing seeded block's ID before the batch call.
	// The list API returns records with id at top level (embedded store.Record).
	var blocksBefore struct {
		Records []struct {
			ID string `json:"id"`
		}
	}
	decode(t, get(t, h, "/api/block?canvas="+tab.ID), &blocksBefore)
	if len(blocksBefore.Records) != 1 {
		t.Fatalf("canvas should have exactly one block after creation; got %d", len(blocksBefore.Records))
	}
	existingBlockID := blocksBefore.Records[0].ID

	// Batch POST /api/block with a single chat item — the guard should fire
	// and return the existing seeded block's ID instead of creating a duplicate.
	reqBody, _ := json.Marshal([]map[string]any{
		{"component": "chat", "canvas": tab.ID},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/block", strings.NewReader(string(reqBody)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201; got %d: %s", rec.Code, strings.TrimSpace(rec.Body.String()))
	}

	var body struct {
		Type    string `json:"type"`
		Count   int    `json:"count"`
		Records []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			Page  string `json:"page"`
			Shows string `json:"shows,omitempty"`
		} `json:"records"`
	}
	decode(t, rec, &body)

	// The response should have exactly one record (the existing block, not a new one).
	if len(body.Records) != 1 {
		t.Fatalf("batch response should contain exactly one record; got %d: %s", len(body.Records), rec.Body.String())
	}
	if body.Count != 1 {
		t.Errorf("count should be 1; got %d: %s", body.Count, rec.Body.String())
	}

	// The returned record's ID should match the existing block (not a new one).
	if body.Records[0].ID == "" {
		t.Fatal("response record should contain an id")
	}
	if body.Records[0].ID != existingBlockID {
		t.Errorf("record id should be the existing block %q, got %q (a duplicate was created)", existingBlockID, body.Records[0].ID)
	}

	// The chat component has no Shows function, so its "shows" value is empty —
	// this matches the single-item guard (api_writes.go returns the same shows).
	if body.Records[0].Shows != "" {
		t.Errorf("chat block should have no shows field; got %q", body.Records[0].Shows)
	}

	// GET blocks for the canvas — confirm exactly one exists (no duplicate created).
	var list struct {
		Records []struct {
			ID string `json:"id"`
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

	// Print the raw body so a future failure is immediately diagnosable.
	fmt.Println("\n--- batch response ---\n" + rec.Body.String() + "\n--- end ---")
}

// BatchMultipleBlocksSkipsDuplicateChat checks that when a batch POST /api/block
// contains multiple items on the same canvas (e.g. a chat block plus other blocks),
// the duplicate-chat guard skips creating a second chat block while still writing
// the others. Acceptance item 1: the existing block's ID is returned for the chat
// item; acceptance item 3: exactly one chat block exists after the call.
func TestBatchMultipleBlocksSkipsDuplicateChat(t *testing.T) {
	// t.Parallel()  // disabled for debugging
	a, h := newApp(t)

	// Create a canvas via API — seeds a system chat block.
	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Outline"}), &tab)

	// Capture the existing seeded block's ID before the batch call.
	var blocksBefore struct {
		Records []struct {
			ID string `json:"id"`
		}
	}
	decode(t, get(t, h, "/api/block?canvas="+tab.ID), &blocksBefore)
	if len(blocksBefore.Records) != 1 {
		t.Fatalf("canvas should have exactly one block after creation; got %d", len(blocksBefore.Records))
	}
	existingBlockID := blocksBefore.Records[0].ID

	hadBlocks, _ := a.Store.List("block", store.ListOptions{})
	beforeCount := len(hadBlocks)

	// Batch POST with: chat block (should be skipped), heading, collection.
	reqBody, _ := json.Marshal([]map[string]any{
		{"component": "chat", "canvas": tab.ID},
		{"component": "heading", "props": map[string]any{"text": "Chapter 1"}, "span": 12},
		{"component": "collection", "props": map[string]any{"type": "task", "label": "To do"}},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/block", strings.NewReader(string(reqBody)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201; got %d: %s", rec.Code, strings.TrimSpace(rec.Body.String()))
	}

	var body struct {
		Type    string `json:"type"`
		Count   int    `json:"count"`
		Records []struct {
			ID, Title, Page, Shows string `json:",omitempty"`
		} `json:"records"`
	}
	decode(t, rec, &body)

	// The first record (the chat item) should return the existing block's ID.
	if body.Records[0].ID != existingBlockID {
		t.Errorf("chat record id should be the existing block %q, got %q", existingBlockID, body.Records[0].ID)
	}

	// Three records in response (chat + heading + collection).
	if len(body.Records) != 3 {
		t.Fatalf("expected 3 records in response; got %d: %s", len(body.Records), rec.Body.String())
	}

	afterBlocks, _ := a.Store.List("block", store.ListOptions{})
	expectedTotal := beforeCount + 2 // existing chat + heading + collection (chat not duplicated)
	if len(afterBlocks) != expectedTotal {
		t.Errorf("expected %d blocks total; got %d: %+v", expectedTotal, len(afterBlocks), afterBlocks)
	}

	// Exactly one chat block on the canvas.
	var list struct {
		Records []struct {
			ID string `json:"id"`
		}
	}
	decode(t, get(t, h, "/api/block?canvas="+tab.ID), &list)
	if len(list.Records) != 1 {
		t.Fatalf("canvas should still have exactly one block; got %d", len(list.Records))
	}
}
