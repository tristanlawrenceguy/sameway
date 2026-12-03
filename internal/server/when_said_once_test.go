package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// When is said once, by one rule for every kind of record. A day of its
// own says it (a task due, an event's start), and so does a count that
// carries one; a record with neither says when it was made, on its own
// page whatever its kind, and in its row unless its kind keeps a day this
// record has none of. Note pages say "Created", everything else still says
// "Added".
func TestWhenIsSaidOnceByOneRule(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	make := func(typ string, fields map[string]any) string {
		t.Helper()
		var rec struct{ ID string }
		decode(t, postJSON(t, h, http.MethodPost, "/api/"+typ, fields), &rec)
		return rec.ID
	}
	const added = `class="sw-detail__when sw-muted sw-small">Added <time`
	const created = `class="sw-detail__when sw-muted sw-small">Created <time`
	for _, c := range []struct {
		typ     string
		fields  map[string]any
		want    bool
		created bool // true when this type says "Created", false for "Added"
		why     string
	}{
		{"note", map[string]any{"title": "Seeds"}, true, true, "a note has no day"},
		{"task", map[string]any{"title": "Order compost"}, true, false, "a task with no day due"},
		{"task", map[string]any{"title": "Pay rent", "due": "2026-12-20T09:00:00Z"}, false, false, "a task's day due says when"},
		{"event", map[string]any{"title": "Stand-up", "starts": "2026-12-10T10:00:00Z"}, false, false, "an event's start says when"},
		{"person", map[string]any{"name": "Priya"}, true, false, "a person nobody has been in touch with"},
	} {
		page := get(t, h, "/t/"+c.typ+"/"+make(c.typ, c.fields)).Body.String()
		wantSpan := ""
		if c.created {
			wantSpan = created
		} else {
			wantSpan = added
		}
		if got := strings.Contains(page, wantSpan); got != c.want {
			t.Errorf("%s: its page says when it was made: %v, want %v", c.why, got, c.want)
		}
	}
	row := func(typ, id string) string {
		t.Helper()
		body := get(t, h, "/t/"+typ).Body.String()
		at := strings.Index(body, "/t/"+typ+"/"+id)
		if at < 0 {
			t.Fatalf("no row for the %s", typ)
		}
		return body[strings.LastIndex(body[:at], "<li") : at+strings.Index(body[at:], "</li>")]
	}
	if r := row("task", make("task", map[string]any{"title": "Mend the fence"})); strings.Contains(r, "Added") {
		t.Errorf("a task with no day is not dated in its row by when it was typed in: %s", r)
	}
	if r := row("note", make("note", map[string]any{"title": "Garlic"})); !strings.Contains(r, `<span class="sw-muted">Created <time`) {
		t.Errorf("a note in its row says when it was made: %s", r)
	}
}
