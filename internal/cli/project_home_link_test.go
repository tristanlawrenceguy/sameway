package cli_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// ProjectCLIcreatesHomeEntryLink checks that running `sameway project create`
// adds one new block on Home where component is "link", href contains the
// new project id, and actor is "system". Acceptance item 1.
func TestProjectCLIcreatesHomeEntryLink(t *testing.T) {
	t.Parallel()
	dir := initWorkspace(t)

	r := run(t, dir, "project", "create", "--set", "title=Test Project", "--json")
	if r.code != 0 {
		t.Fatalf("project create failed: %s", r.stderr)
	}
	var proj struct{ ID string }
	if err := json.Unmarshal([]byte(r.stdout), &proj); err != nil || proj.ID == "" {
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
		if strings.Contains(href, "/t/project/"+proj.ID) && fields["actor"] == "system" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("home should have a link block pointing to /t/project/%s by system; got %d blocks: %+v",
			proj.ID, len(blocks), blocks)
	}
}

// ProjectCLIcreatesLinkToCorrectURL checks that the home-entry link on Home
// points to `/t/project/<id>` of the newly created project. Acceptance item 1.
func TestProjectCLIcreatesLinkToCorrectURL(t *testing.T) {
	t.Parallel()
	dir := initWorkspace(t)

	r := run(t, dir, "project", "create", "--set", "title=My Project", "--json")
	if r.code != 0 {
		t.Fatalf("project create failed: %s", r.stderr)
	}
	var proj struct{ ID string }
	json.Unmarshal([]byte(r.stdout), &proj)

	r = run(t, dir, "block", "list", "--where", "component=link", "--where", "canvas=", "--json")
	if r.code != 0 {
		t.Fatalf("block list failed: %s", r.stderr)
	}
	var blocks []map[string]any
	json.Unmarshal([]byte(r.stdout), &blocks)

	want := "/t/project/" + proj.ID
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

// ProjectCLIcreatesTwoDistinctHomeLinks checks that running the CLI command
// twice with different names creates two distinct home-entry link blocks.
func TestProjectCLIcreatesTwoDistinctHomeLinks(t *testing.T) {
	t.Parallel()
	dir := initWorkspace(t)

	first := run(t, dir, "project", "create", "--set", "title=First Project", "--json")
	if first.code != 0 {
		t.Fatalf("first create failed: %s", first.stderr)
	}
	var p1 struct{ ID string }
	json.Unmarshal([]byte(first.stdout), &p1)

	second := run(t, dir, "project", "create", "--set", "title=Second Project", "--json")
	if second.code != 0 {
		t.Fatalf("second create failed: %s", second.stderr)
	}
	var p2 struct{ ID string }
	json.Unmarshal([]byte(second.stdout), &p2)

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
		if strings.Contains(href, "/t/project/"+p1.ID) {
			found1 = true
		}
		if strings.Contains(href, "/t/project/"+p2.ID) {
			found2 = true
		}
	}
	if !found1 || !found2 {
		t.Errorf("home should have two distinct link blocks for %s and %s; got %d: %+v",
			p1.ID, p2.ID, len(blocks), blocks)
	}
	if len(blocks) != 2 {
		t.Errorf("expected exactly 2 home-entry link blocks, got %d", len(blocks))
	}
}
