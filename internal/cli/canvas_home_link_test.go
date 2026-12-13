package cli_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// CanvasCLIcreatesHomeEntryLink checks that running `sameway canvas create`
// adds one new block on Home where component is "link", href contains the
// new canvas id, and actor is "system". Acceptance item 1.
func TestCanvasCLIcreatesHomeEntryLink(t *testing.T) {
	t.Parallel()
	dir := initWorkspace(t)

	r := run(t, dir, "canvas", "create", "--set", "name=Test Canvas", "--json")
	if r.code != 0 {
		t.Fatalf("canvas create failed: %s", r.stderr)
	}
	var canvas struct{ ID string }
	if err := json.Unmarshal([]byte(r.stdout), &canvas); err != nil || canvas.ID == "" {
		t.Fatalf("create --json should print the record: %v\n%s", err, r.stdout)
	}

	r = run(t, dir, "block", "list", "--where", "component=link", "--where", "canvas=", "--json")
	if r.code != 0 {
		t.Fatalf("block list failed: %s", r.stderr)
	}
	var blocks []map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &blocks); err != nil {
		t.Fatalf("block list --json should be an array: %v\n%s", err, r.stdout)
	}

	found := false
	for _, b := range blocks {
		fields, _ := b["fields"].(map[string]any)
		props, _ := fields["props"].(map[string]any)
		href, _ := props["href"].(string)
		if strings.Contains(href, "/c/"+canvas.ID) && fields["actor"] == "system" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("home should have a link block pointing to /c/%s by system; got %d blocks: %+v",
			canvas.ID, len(blocks), blocks)
	}
}

// CanvasCLIcreatesLinkToCorrectURL checks that the home-entry link on Home
// points to `/c/<id>` of the newly created canvas. Acceptance item 2.
func TestCanvasCLIcreatesLinkToCorrectURL(t *testing.T) {
	t.Parallel()
	dir := initWorkspace(t)

	r := run(t, dir, "canvas", "create", "--set", "name=My Tab", "--json")
	if r.code != 0 {
		t.Fatalf("canvas create failed: %s", r.stderr)
	}
	var canvas struct{ ID string }
	json.Unmarshal([]byte(r.stdout), &canvas)

	r = run(t, dir, "block", "list", "--where", "component=link", "--where", "canvas=", "--json")
	if r.code != 0 {
		t.Fatalf("block list failed: %s", r.stderr)
	}
	var blocks []map[string]any
	json.Unmarshal([]byte(r.stdout), &blocks)

	want := "/c/" + canvas.ID
	for _, b := range blocks {
		fields, _ := b["fields"].(map[string]any)
		props, _ := fields["props"].(map[string]any)
		href, _ := props["href"].(string)
		if href == want {
			return // correct URL found
		}
	}
	t.Errorf("home link should point to %s; got links: %+v", want, blocks)
}

// CanvasCLIcreatesTwoDistinctHomeLinks checks that running the CLI command
// twice with different names creates two distinct home-entry link blocks.
// Acceptance item 3.
func TestCanvasCLIcreatesTwoDistinctHomeLinks(t *testing.T) {
	t.Parallel()
	dir := initWorkspace(t)

	first := run(t, dir, "canvas", "create", "--set", "name=First Canvas", "--json")
	if first.code != 0 {
		t.Fatalf("first create failed: %s", first.stderr)
	}
	var c1 struct{ ID string }
	json.Unmarshal([]byte(first.stdout), &c1)

	second := run(t, dir, "canvas", "create", "--set", "name=Second Canvas", "--json")
	if second.code != 0 {
		t.Fatalf("second create failed: %s", second.stderr)
	}
	var c2 struct{ ID string }
	json.Unmarshal([]byte(second.stdout), &c2)

	r := run(t, dir, "block", "list", "--where", "component=link", "--where", "canvas=", "--json")
	if r.code != 0 {
		t.Fatalf("block list failed: %s", r.stderr)
	}
	var blocks []map[string]any
	json.Unmarshal([]byte(r.stdout), &blocks)

	found1, found2 := false, false
	for _, b := range blocks {
		fields, _ := b["fields"].(map[string]any)
		props, _ := fields["props"].(map[string]any)
		href, _ := props["href"].(string)
		if strings.Contains(href, "/c/"+c1.ID) {
			found1 = true
		}
		if strings.Contains(href, "/c/"+c2.ID) {
			found2 = true
		}
	}
	if !found1 || !found2 {
		t.Errorf("home should have two distinct link blocks for %s and %s; got %d: %+v",
			c1.ID, c2.ID, len(blocks), blocks)
	}
	if len(blocks) != 2 {
		t.Errorf("expected exactly 2 home-entry link blocks, got %d", len(blocks))
	}
}
