package api_test

import (
	"net/http"
	"strings"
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

// CanvasCreatedViaAPIAppearsOnHome checks that POST /api/canvas creates a
// home-entry link block on Home (canvas="") pointing at the new canvas, so
// it appears as a clickable link among other home-entry links. Acceptance item 1:
// newly created canvases appear in the Home page layout.
func TestCanvasCreatedViaAPIAppearsOnHome(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"title": "Test Canvas"}), &tab)

	var blocks struct {
		Records []struct {
			ID     string
			Fields map[string]any `json:"fields"`
		}
	}
	decode(t, get(t, h, "/api/block?where=component%3Dlink&canvas="), &blocks)

	var found bool
	for _, b := range blocks.Records {
		if props, ok := b.Fields["props"].(map[string]any); ok {
			if href, _ := props["href"].(string); href == "/c/"+tab.ID && props["label"] == "Test Canvas" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Errorf("Home should have a home-entry link to /c/%s with label %q; got %d blocks", tab.ID, "Test Canvas", len(blocks.Records))
		for _, b := range blocks.Records {
			t.Logf("  block: component=%v canvas=%q actor=%v props=%v", b.Fields["component"], b.Fields["canvas"], b.Fields["actor"], b.Fields["props"])
		}
	}
}

// CanvasCreatedViaAPIWithNoTitleHasNoHomeLink checks that a canvas created via
// the API with no meaningful title does not get an empty home-entry link.
func TestCanvasCreatedViaAPIWithNoTitleHasNoHomeLink(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Get the count of existing link blocks on Home before creation.
	var before struct {
		Records []struct{}
	}
	decode(t, get(t, h, "/api/block?where=component%3Dlink&canvas="), &before)
	beforeCount := len(before.Records)

	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{}), &tab)

	var after struct {
		Records []struct{}
	}
	decode(t, get(t, h, "/api/block?where=component%3Dlink&canvas="), &after)
	if len(after.Records) != beforeCount {
		t.Errorf("canvas with no title should not add a home-entry link: was %d blocks, now %d", beforeCount, len(after.Records))
	}
}

// CanvasCreatedViaAPIAppearsInTabBar checks that a newly created canvas via
// POST /api/canvas appears in the Home page tab bar as a clickable link.
// Acceptance item 2.
func TestCanvasCreatedViaAPIAppearsInTabBar(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "My Tab"}), &tab)

	body := get(t, h, "/").Body.String()

	if !strings.Contains(body, `href="/c/`+tab.ID+`"`) {
		t.Errorf("the Home page tab bar should link to the newly created canvas /c/%s; body:\n%s", tab.ID, truncate(body))
	}
}
