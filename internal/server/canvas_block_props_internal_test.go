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

// TestBlockPropsExtractsByteSlice verifies the blockProps helper returns a map
// when props is stored as []byte containing valid JSON (direct SQL writes from
// older code paths).
func TestBlockPropsExtractsByteSlice(t *testing.T) {
	t.Parallel()

	bts, _ := json.Marshal(map[string]any{"label": "From Bytes", "href": "/project/1"})
	rec := store.Record{Fields: map[string]any{"props": bts}}
	m := blockProps(rec)
	if m == nil {
		t.Fatal("blockProps should return non-nil for []byte props with valid JSON")
	}
	if m["label"] != "From Bytes" {
		t.Errorf("expected label From Bytes, got %v", m["label"])
	}
}

// TestBlockPropsExtractsDoubleEncodedJSON verifies the blockProps helper returns
// a map when props is stored as a double-encoded JSON string — i.e. the value in
// the database is a quoted JSON string containing another JSON object, such as
// "{\"label\":\"Double\",\"href\":\"/double\"}" (the outer quotes and escapes are
// part of what was written to SQLite by an older serialization path).
func TestBlockPropsExtractsDoubleEncodedJSON(t *testing.T) {
	t.Parallel()

	innerObj := map[string]any{"label": "Double", "href": "/double"}
	innerBytes, _ := json.Marshal(innerObj)
	doubleEncoded := string(json.RawMessage(`"` + string(innerBytes) + `"`))
	rec := store.Record{Fields: map[string]any{"props": doubleEncoded}}
	m := blockProps(rec)
	if m == nil {
		t.Fatal("blockProps should return non-nil for double-encoded JSON-string props")
	}
	if m["label"] != "Double" {
		t.Errorf("expected label Double, got %v", m["label"])
	}
}

// TestBlockPropsNilWhitespaceString verifies that a whitespace-only string
// for props returns nil — not a crash or an empty map.
func TestBlockPropsNilWhitespaceString(t *testing.T) {
	t.Parallel()

	rec := store.Record{Fields: map[string]any{"props": "   \t\n  "}}
	if blockProps(rec) != nil {
		t.Fatal("blockProps should return nil for whitespace-only string props")
	}
}

// TestBlockPropsNilJSONArray verifies that a JSON array (not an object/map)
// stored as props returns nil — only map[string]any is accepted.
func TestBlockPropsNilJSONArray(t *testing.T) {
	t.Parallel()

	arrJSON, _ := json.Marshal([]string{"one", "two"})
	rec := store.Record{Fields: map[string]any{"props": string(arrJSON)}}
	if blockProps(rec) != nil {
		t.Fatal("blockProps should return nil for JSON array props")
	}
}

// TestBlockPropsNilEmptyByteSlice verifies that an empty []byte returns nil.
func TestBlockPropsNilEmptyByteSlice(t *testing.T) {
	t.Parallel()

	rec := store.Record{Fields: map[string]any{"props": []byte{}}}
	if blockProps(rec) != nil {
		t.Fatal("blockProps should return nil for empty []byte props")
	}
}

// TestBlockPropsNilInvalidJSONByteSlice verifies that a []byte containing
// invalid JSON returns nil.
func TestBlockPropsNilInvalidJSONByteSlice(t *testing.T) {
	t.Parallel()

	rec := store.Record{Fields: map[string]any{"props": []byte("not json at all")}}
	if blockProps(rec) != nil {
		t.Fatal("blockProps should return nil for invalid JSON in []byte props")
	}
}

// TestBlockPropsNilJSONPrimitive verifies that a JSON primitive (number, bool,
// string literal) stored as props returns nil — only map[string]any is accepted.
func TestBlockPropsNilJSONPrimitive(t *testing.T) {
	t.Parallel()

	rec := store.Record{Fields: map[string]any{"props": "42"}}
	if blockProps(rec) != nil {
		t.Fatal("blockProps should return nil for JSON number props")
	}

	rec.Fields["props"] = `"just a string"`
	if blockProps(rec) != nil {
		t.Fatal("blockProps should return nil for quoted-string JSON props")
	}
}
