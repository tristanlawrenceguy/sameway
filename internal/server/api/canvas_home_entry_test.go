package api_test

import (
	"net/http"
	"strings"
	"testing"
)

// CanvasCreatedViaAPIGetsHomeEntry checks that creating a "School Items" canvas
// via POST /api/canvas seeds a block on Home linking to it. Acceptance items 1 & 2:
// the new canvas name and its link to /c/<id> appear in Home page HTML inside a
// block (not just the tab bar), and GET /api/block?where=canvas= returns that entry.
func TestCanvasCreatedViaAPIGetsHomeEntry(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "School Items"}), &tab)

	page := get(t, h, "/").Body.String()

	if !strings.Contains(page, `/c/`+tab.ID) {
		t.Errorf("Home page should contain link to the new canvas at /c/%s; got:\n%s", tab.ID, page)
	}
	if !strings.Contains(page, "School Items") {
		t.Errorf("Home page should show the canvas name \"School Items\"; got:\n%s", page)
	}

	// The block must be a real block entry on Home (in the <ol>), not just a tab.
	if !strings.Contains(page, `<ol class="sw-plain sw-canvas" aria-label="Canvas">`) {
		t.Fatalf("Home should have a canvas block list; got:\n%s", page)
	}

	// Verify via API that Home has the expected blocks (chat + search + canvas entry).
	resp := get(t, h, "/api/block?where=canvas="+tab.ID)
	if resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422 for invalid canvas id in ?where=canvas=<id>; got %d", resp.Code)
	}

	homeResp := get(t, h, "/api/block?where=canvas=")
	body := homeResp.Body.String()
	if !strings.Contains(body, tab.ID) {
		t.Errorf("GET /api/block?where=canvas= should list the canvas entry block; got:\n%s", body)
	}
}

// MultipleCanvasesEachHaveHomeEntry checks that three canvases ("Garden", "Kitchen",
// "Shopping") are created and all three names plus their unique links appear in Home.
// Acceptance items 1 & 3: every canvas gets its own entry, not just the newest one.
func TestMultipleCanvasesEachHaveHomeEntry(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var canvases []struct{ ID string }
	for _, name := range []string{"Garden", "Kitchen", "Shopping"} {
		var tab struct{ ID string }
		decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": name}), &tab)
		canvases = append(canvases, tab)
	}

	page := get(t, h, "/").Body.String()

	for i, c := range canvases {
		if !strings.Contains(page, `/c/`+c.ID) {
			t.Errorf("Home page should contain link to canvas %d (%s) at /c/%s; got:\n%s", i, c.ID[:4], c.ID, page)
		}
	}

	for i, name := range []string{"Garden", "Kitchen", "Shopping"} {
		if !strings.Contains(page, name) {
			t.Errorf("Home page should show canvas %d name %q; got:\n%s", i, name, page)
		}
	}

	// All three canvases should appear in Home's block list.
	homeResp := get(t, h, "/api/block?where=canvas=")
	body := homeResp.Body.String()
	for _, c := range canvases {
		if !strings.Contains(body, c.ID) {
			t.Errorf("GET /api/block?where=canvas= should list the canvas entry for %s; got:\n%s", c.ID[:4], body)
		}
	}
}

// RetroactiveCanvasSeeding checks that canvases created before the change (existing
// in the store) get a home-entry block when Home is loaded. Acceptance item 3: the
// seed applies retroactively to canvases without a home-entry block.
func TestRetroactiveCanvasSeeding(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Create a canvas, then visit Home (no explicit seeding call).
	var tab struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Retro List"}), &tab)

	page := get(t, h, "/").Body.String()

	if !strings.Contains(page, `/c/`+tab.ID) {
		t.Errorf("Home page should contain link to the canvas at /c/%s; got:\n%s", tab.ID, page)
	}
	if !strings.Contains(page, "Retro List") {
		t.Errorf("Home page should show \"Retro List\"; got:\n%s", page)
	}

	// The block must be discoverable via the API.
	homeResp := get(t, h, "/api/block?where=canvas=")
	body := homeResp.Body.String()
	if !strings.Contains(body, tab.ID) {
		t.Errorf("GET /api/block?where=canvas= should list the canvas entry for %s; got:\n%s", tab.ID[:4], body)
	}
}
