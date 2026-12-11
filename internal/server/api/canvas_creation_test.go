package api_test

import (
	"net/http"
	"testing"
)

// CanvasCreatedViaAPIHasContent checks that POST /api/canvas creates a canvas
// with at least one block on it (a heading), so the canvas is not empty when
// opened. Acceptance item 1: the canvas needs content immediately after creation.
func TestCanvasCreatedViaAPIHasContent(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Medicines"}), &tab)

	var blocks struct {
		Records []struct {
			Fields map[string]any `json:"fields"`
		}
	}
	decode(t, get(t, h, "/api/block?canvas="+tab.ID), &blocks)
	if len(blocks.Records) == 0 {
		t.Errorf("canvas %q should have at least one block after creation; got %d blocks", tab.ID, len(blocks.Records))
	}
}

// CanvasCreatedViaAPIHasActivityLogEntry checks that creating a canvas through
// the API writes an activity log entry with the correct action. Acceptance item 4:
// the canvas appears in the activity log with a proper action entry.
func TestCanvasCreatedViaAPIHasActivityLogEntry(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)

	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Medicines"}), &tab)

	entry := newestEntry(t, a.Store)
	if entry == nil {
		t.Fatal("activity log should have an entry after creating a canvas")
	}
	action, _ := entry.Fields["action"].(string)
	if action != "created" {
		t.Errorf("canvas creation activity entry should have action %q; got %q", "created", action)
	}
	target, _ := entry.Fields["target"].(string)
	if target != "canvas" {
		t.Errorf("canvas creation activity entry should target canvas; got %q", target)
	}
}
