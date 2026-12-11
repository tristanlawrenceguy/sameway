package server_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// CanvasActivityPage checks that canvas creation and deletion via the API
// appear in the Activity log at /activity, as plain text with a link to
// the canvas. Acceptance items 1, 2 & 3.

func TestCanvasCreatedViaAPIAppearsOnActivityPage(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var canvas struct{ ID string }
	body := postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "Shopping List"})
	if err := json.Unmarshal(body.Body.Bytes(), &canvas); err != nil {
		t.Fatalf("decode canvas response: %v", err)
	}

	actBody := get(t, h, "/activity").Body.String()
	text := said(actBody)

	if !strings.Contains(text, "Shopping List") {
		t.Errorf("activity page should mention the new canvas named 'Shopping List'\n%s", truncate(actBody))
	}
	if !strings.Contains(text, "created") && !strings.Contains(text, "Created") {
		t.Errorf("activity page should contain an action verb like 'created' or 'Added' for canvas creation\n%s", truncate(actBody))
	}
	if !strings.Contains(actBody, `href="/c/`+canvas.ID) {
		t.Errorf("the entry should have a link to /c/%s\n%s", canvas.ID, truncate(actBody))
	}
}

func TestCanvasDeletedViaAPIAppearsOnActivityPage(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var canvas struct{ ID string }
	postJSON(t, h, http.MethodPost, "/api/canvas", map[string]any{"name": "To Delete"})

	var listResp struct {
		Records []struct{ ID string } `json:"records"`
	}
	decode(t, get(t, h, "/api/canvas"), &listResp)
	if len(listResp.Records) == 0 {
		t.Fatal("no canvas returned from GET /api/canvas")
	}
	canvas.ID = listResp.Records[0].ID

	deleteResp := postJSON(t, h, http.MethodDelete, "/api/canvas/"+canvas.ID, nil)
	if deleteResp.Code != http.StatusOK {
		t.Fatalf("DELETE /api/canvas/%s returned %d", canvas.ID, deleteResp.Code)
	}

	actBody := get(t, h, "/activity").Body.String()
	text := said(actBody)

	if !strings.Contains(text, "To Delete") {
		t.Errorf("activity page should mention the deleted canvas named 'To Delete'\n%s", truncate(actBody))
	}
	if !strings.Contains(text, "removed") && !strings.Contains(text, "deleted") {
		t.Errorf("activity page should contain an action verb like 'removed' or 'deleted' for canvas deletion\n%s", truncate(actBody))
	}
	if strings.Contains(actBody, `href="/c/`+canvas.ID) {
		t.Errorf("the entry should not have a link to the deleted canvas /c/%s\n%s", canvas.ID, truncate(actBody))
	}
}
