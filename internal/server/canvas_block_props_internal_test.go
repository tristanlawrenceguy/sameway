package server

import (
	"encoding/json"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// TestBlockPropsExtractsMapStringAny verifies the blockProps helper returns a
// map when props is already a map[string]any.
func TestBlockPropsExtractsMapStringAny(t *testing.T) {
	t.Parallel()

	rec := store.Record{Fields: map[string]any{"props": map[string]any{"label": "Hello", "href": "/x"}}}
	m := blockProps(rec)
	if m == nil {
		t.Fatal("blockProps should return non-nil for map[string]any props")
	}
	if m["label"] != "Hello" {
		t.Errorf("expected label Hello, got %v", m["label"])
	}
}

// TestBlockPropsExtractsJSONString verifies the blockProps helper returns a
// map when props is stored as a JSON-encoded string.
func TestBlockPropsExtractsJSONString(t *testing.T) {
	t.Parallel()

	raw, _ := json.Marshal(map[string]any{"label": "From JSON", "href": "/t/project/abc"})
	rec := store.Record{Fields: map[string]any{"props": string(raw)}}
	m := blockProps(rec)
	if m == nil {
		t.Fatal("blockProps should return non-nil for JSON-string props")
	}
	if m["label"] != "From JSON" {
		t.Errorf("expected label From JSON, got %v", m["label"])
	}
}

// TestBlockPropsReturnsNil verifies the helper returns nil when props is
// neither map[string]any nor a valid JSON string.
func TestBlockPropsReturnsNil(t *testing.T) {
	t.Parallel()

	rec := store.Record{Fields: map[string]any{"props": 42}}
	if blockProps(rec) != nil {
		t.Fatal("blockProps should return nil for non-string, non-map props")
	}

	rec.Fields["props"] = ""
	if blockProps(rec) != nil {
		t.Fatal("blockProps should return nil for empty string props")
	}

	rec.Fields["props"] = "not json"
	if blockProps(rec) != nil {
		t.Fatal("blockProps should return nil for invalid JSON-string props")
	}
}
