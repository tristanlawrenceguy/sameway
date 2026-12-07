package server_test

// Search hits on /api/search must carry a human-readable type_label alongside
// the raw type name, so agents and people can understand what they're looking at
// without making an extra describe call.  The existing "type" field stays as-is.

import (
	"net/http"
	"testing"
)

// TestAPISearchHitsIncludeTypeLabel verifies that every hit returned by
// /api/search includes a non-empty type_label with the human-readable label.
// Covers acceptance items 1 and 4: type_label exists and is populated; type
// field remains unchanged (raw name like "task").
func TestAPISearchHitsIncludeTypeLabel(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	// Seed one record of each kind so we get hits for both types.
	a.Store.Create("note", map[string]any{"title": "Call mum"})
	a.Store.Create("task", map[string]any{"title": "Buy medicine"})

	var out struct {
		Hits []struct {
			Type      string `json:"type"`
			TypeLabel string `json:"type_label"`
		}
	}
	rec := get(t, h, "/api/search?q=mum")
	wantStatus(t, rec, http.StatusOK)
	decode(t, rec, &out)

	if len(out.Hits) == 0 {
		t.Fatal("expected search hits for 'mum', got none")
	}

	for _, hit := range out.Hits {
		if hit.TypeLabel == "" {
			t.Errorf("hit type %q should have a non-empty type_label", hit.Type)
		}
		// The raw "type" field must still be the internal name.
		if hit.Type != "note" && hit.Type != "task" {
			t.Errorf("unexpected hit type: %q", hit.Type)
		}
	}

	// Check that specific types have their expected NavLabel values.
	typeLabelByType := make(map[string]string)
	for _, hit := range out.Hits {
		if _, ok := typeLabelByType[hit.Type]; !ok {
			typeLabelByType[hit.Type] = hit.TypeLabel
		}
	}

	if got, ok := typeLabelByType["note"]; ok && got != "notes" {
		t.Errorf("type note: type_label = %q, want %q", got, "notes")
	}
	if got, ok := typeLabelByType["task"]; ok && got != "tasks" {
		t.Errorf("type task: type_label = %q, want %q", got, "tasks")
	}
}
