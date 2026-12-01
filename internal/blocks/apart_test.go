package blocks_test

import (
	"testing"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/blocks"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
)

// TestRecordWaysReturnsNilForUndatedTypes checks that RecordWays returns nil
// when called with a type whose DayField() is empty (like notes, actions).
// This makes Apart skip timestamp-based disambiguation and fall through to
// ordinal ranking via rank.
//
// Covers acceptance #1: RecordWays returns nil for undated types.
func TestRecordWaysReturnsNilForUndatedTypes(t *testing.T) {
	t.Parallel()

	fixedTime := time.Date(2025, 10, 6, 6, 48, 30, 0, time.UTC)
	ws := &blocks.Workspace{Clock: func() time.Time { return fixedTime }}

	// A minimal undated type: no datetime fields at all (like notes).
	typ := &schema.Type{Name: "note", Fields: []schema.Field{{Name: "title", Type: "string"}}}
	rec := &store.Record{
		ID:        "n1",
		Type:      "note",
		CreatedAt: fixedTime,
		Fields:    map[string]any{"title": "Meeting notes"},
	}

	got := ws.RecordWays(typ, rec)
	if got != nil {
		t.Errorf("RecordWays(undated type, record) = %q; want nil so Apart falls through to ordinal ranking", got)
	}
}

// TestRecordWaysReturnsThreeWaysForDatedTypes checks that RecordWays returns
// exactly three elements for types with a datetime day field (like tasks with
// due dates). The first element is the day words, second and third are moment
// and second disambiguators.
//
// Covers acceptance #1: RecordWays returns three ways for dated types.
func TestRecordWaysReturnsThreeWaysForDatedTypes(t *testing.T) {
	t.Parallel()

	fixedTime := time.Date(2025, 10, 6, 6, 48, 30, 0, time.UTC)
	ws := &blocks.Workspace{Clock: func() time.Time { return fixedTime }}

	// A minimal dated type with a "due" datetime field (like tasks).
	typ := &schema.Type{Name: "task", Fields: []schema.Field{
		{Name: "title", Type: "string"},
		{Name: "due", Type: "datetime"},
	}}
	rec := &store.Record{
		ID:        "t1",
		Type:      "task",
		CreatedAt: fixedTime,
		Fields:    map[string]any{"title": "Call plumber", "due": "2025-10-09T09:00:00Z"},
	}

	got := ws.RecordWays(typ, rec)
	if got == nil {
		t.Fatal("RecordWays(dated type, record) = nil; want three disambiguation ways")
	}
	if len(got) != 3 {
		t.Errorf("len(RecordWays(dated type, record)) = %d; want 3", len(got))
		return
	}
	if got[0] == "" {
		t.Error("first way (day words) is empty for a dated type with due set")
	}
	if len(got[1]) < 6 || got[1][:6] != "added " {
		t.Errorf("second way = %q; want \"added <moment>\"", got[1])
	}
	if len(got[2]) < 6 || got[2][:6] != "added " {
		t.Errorf("third way = %q; want \"added <seconds>\"", got[2])
	}
}

// TestRecordWaysTwoNotesWithSameTitleReturnsNil checks that two notes with the
// same title get nil ways, so Apart falls through to ordinal ranking. This is
// the core regression for backlog 1051: "(added ...)" suffixes must not appear.
//
// Covers acceptance #2 (unit-level): duplicate-titled notes use ordinal labels.
func TestRecordWaysTwoNotesWithSameTitleReturnsNil(t *testing.T) {
	t.Parallel()

	fixedTime := time.Date(2025, 10, 6, 6, 48, 30, 0, time.UTC)
	ws := &blocks.Workspace{Clock: func() time.Time { return fixedTime }}

	typ := &schema.Type{Name: "note", Fields: []schema.Field{{Name: "title", Type: "string"}}}

	// Two notes with identical titles but different creation times.
	rec1 := &store.Record{ID: "n1", Type: "note", CreatedAt: fixedTime, Fields: map[string]any{"title": "Meeting notes"}}
	rec2 := &store.Record{ID: "n2", Type: "note", CreatedAt: fixedTime.Add(time.Minute), Fields: map[string]any{"title": "Meeting notes"}}

	got1 := ws.RecordWays(typ, rec1)
	got2 := ws.RecordWays(typ, rec2)

	if got1 != nil {
		t.Errorf("RecordWays for first note = %q; want nil", got1)
	}
	if got2 != nil {
		t.Errorf("RecordWays for second note = %q; want nil", got2)
	}
}
