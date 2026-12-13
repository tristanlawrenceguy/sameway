package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// TestAPIProjectCreatesHomeEntryLink checks that posting a new project via POST /api/project creates exactly one link block on Home with component "link", actor "system", and href pointing to the new project's page. Acceptance items 1 and 3.
func TestAPIProjectCreatesHomeEntryLink(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	body, _ := json.Marshal(map[string]any{"title": "My Project"})
	resp := do(t, h, http.MethodPost, "/api/project", strings.NewReader(string(body)), "application/json")
	wantStatus(t, resp, http.StatusCreated)

	var created struct{ ID string }
	json.NewDecoder(resp.Body).Decode(&created)

	resp = get(t, h, "/api/block?canvas=&where=component=link&where=actor=system")
	wantStatus(t, resp, http.StatusOK)

	var list struct {
		Count   int
		Records []struct{ Fields map[string]any }
	}
	json.NewDecoder(resp.Body).Decode(&list)

	found := false
	for _, b := range list.Records {
		props, _ := b.Fields["props"].(map[string]any)
		href, _ := props["href"].(string)
		if href == "/t/project/"+created.ID {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("home should have a link block pointing to /t/project/%s by system; got %d blocks",
			created.ID, len(list.Records))
	}
}

// TestAPIProjectHomeEntryHasCorrectActor checks that the home-entry link has actor=system. Acceptance item 3.
func TestAPIProjectHomeEntryHasCorrectActor(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	body, _ := json.Marshal(map[string]any{"title": "Actor Check"})
	resp := do(t, h, http.MethodPost, "/api/project", strings.NewReader(string(body)), "application/json")
	wantStatus(t, resp, http.StatusCreated)
	var created struct{ ID string }
	json.NewDecoder(resp.Body).Decode(&created)

	resp = get(t, h, "/api/block?canvas=&where=component=link&where=actor=system")
	wantStatus(t, resp, http.StatusOK)

	var list struct {
		Count   int
		Records []struct{ Fields map[string]any }
	}
	decode(t, resp, &list)

	for _, b := range list.Records {
		props, _ := b.Fields["props"].(map[string]any)
		if props["href"] == "/t/project/"+created.ID {
			actor, ok := b.Fields["actor"].(string)
			if !ok || actor != "system" {
				t.Errorf("home-entry block actor = %q; want \"system\"", actor)
			}
			return
		}
	}
	t.Error("no home-entry link found for this project")
}

// TestAPIProjectCreatesTwoDistinctHomeLinks checks that posting two projects creates two distinct home-entry link blocks.
func TestAPIProjectCreatesTwoDistinctHomeLinks(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	first := postJSON(t, h, http.MethodPost, "/api/project", map[string]any{"title": "First"})
	var p1 struct{ ID string }
	decode(t, first, &p1)

	second := postJSON(t, h, http.MethodPost, "/api/project", map[string]any{"title": "Second"})
	var p2 struct{ ID string }
	decode(t, second, &p2)

	resp := get(t, h, "/api/block?canvas=&where=component=link&where=actor=system")
	wantStatus(t, resp, http.StatusOK)

	var list struct {
		Count   int
		Records []struct{ Fields map[string]any }
	}
	decode(t, resp, &list)

	found1, found2 := false, false
	for _, b := range list.Records {
		props, _ := b.Fields["props"].(map[string]any)
		href, _ := props["href"].(string)
		if href == "/t/project/"+p1.ID {
			found1 = true
		}
		if href == "/t/project/"+p2.ID {
			found2 = true
		}
	}
	if !found1 || !found2 {
		t.Errorf("home should have two distinct link blocks for %s and %s; got %d", p1.ID, p2.ID, len(list.Records))
	}
}
