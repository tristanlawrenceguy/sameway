package server_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/look"
	"github.com/tristanlawrenceguy/sameway/internal/records"
)

// A block in the bar along the top keeps one control, the way to its own
// page, so it and its control share a line of a phone's header. Remove is
// on that page, by name, for a person and an agent alike; it takes the
// block off, returns to the tab it was on, and one Undo is offered.
// Someone who may only look is not offered it.
func TestABlockInTheHeaderIsRemovedFromItsOwnPage(t *testing.T) {
	t.Parallel()
	a, h := newApp(t)
	page := get(t, h, "/").Body.String()
	strip := page[strings.Index(page, `sw-strip--header`):strings.Index(page, `</header>`)]
	if !strings.Contains(strip, "Expand") || strings.Contains(strip, "/delete") || strings.Contains(strip, "Remove") {
		t.Fatalf("the header's block should offer Expand alone: %s", truncate(strip))
	}
	id := regexp.MustCompile(`href="/canvas/([a-z0-9]+)"`).FindStringSubmatch(strip)
	if id == nil {
		t.Fatalf("Expand should lead to the block's own page: %s", truncate(strip))
	}
	own := get(t, h, "/canvas/"+id[1]).Body.String()
	o, _ := look.Page(own)
	found := false
	for _, c := range o.Controls {
		found = found || c.Kind == "button" && c.Name == "Remove Search"
	}
	if !found || len(o.Problems) != 0 {
		t.Errorf("the block's own page should offer a button named Remove Search and read cleanly: %v", o.Problems)
	}
	looker := records.Visitor{Name: "Hana", Login: "hana@example.com", Access: records.View}
	if theirs := as(t, h, looker, http.MethodGet, "/canvas/"+id[1], "", "").Body.String(); strings.Contains(theirs, "/canvas/"+id[1]+"/delete") {
		t.Error("someone who may only look is not offered Remove")
	}

	// A block in a column of the page keeps both, as before.
	if main := page[strings.Index(page, `<main`):]; !strings.Contains(main, "/delete") {
		t.Error("a block on the page itself should still offer Remove where it is")
	}

	rec := postForm(t, h, "/canvas/"+id[1]+"/delete", map[string][]string{"from": {"/"}})
	if loc := rec.Header().Get("Location"); !strings.HasPrefix(loc, "/") || strings.HasPrefix(loc, "/canvas/") {
		t.Errorf("removing it returns to its tab, not its own page that is gone: %q", loc)
	}
	if after := after(t, h, rec).Body.String(); !strings.Contains(after, "Removed") || !strings.Contains(after, "Undo") || strings.Contains(after, `sw-strip--header`) {
		t.Errorf("the block is gone from the header, said so, with Undo: %s", truncate(said(after)))
	}
	if _, err := a.Store.Get(records.BlockType, id[1]); err == nil {
		t.Error("the block should be gone")
	}
}
