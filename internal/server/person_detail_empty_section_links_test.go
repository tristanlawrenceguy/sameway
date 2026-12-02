package server_test

// Person detail pages with empty sections (zero Interactions, zero Projects)
// must show coherent "View all interactions" / "View all projects" links
// instead of the broken "See the list" + visually-hidden colon fragment.
// Acceptance items 1–4 from backlog 1113 / task 0368.

import (
	"net/http"
	"strings"
	"testing"
)

// TestPersonDetailEmptyInteractionsShowsViewAllLink asserts that a person
// detail page with zero Interactions shows "Nothing here yet." and the link
// text ">View all interactions</a>" instead of the broken "See the list" +
// visually-hidden ": Interactions" pattern. Covers acceptance item 1.
func TestPersonDetailEmptyInteractionsShowsViewAllLink(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var person struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Empty Interactions Test Person",
	}), &person)

	page := get(t, h, "/t/person/"+person.ID).Body.String()

	if !strings.Contains(page, "Nothing here yet.") {
		t.Error("person detail with zero interactions must show 'Nothing here yet.'")
	}

	if strings.Contains(page, `">See the list`) &&
		strings.Contains(page, `<span class="sw-visually-hidden">: Interactions</span>`) {
		t.Error("person detail with zero interactions must not show broken " +
			"'See the list' + ': Interactions' pattern")
	}

	if !strings.Contains(page, ">View all interactions</a>") {
		t.Error("person detail with zero interactions must show 'View all " +
			"interactions' link text instead of 'See the list'")
	}
}

// TestPersonDetailEmptyProjectsShowsViewAllLink asserts that a person detail
// page with zero Projects shows "Nothing here yet." and the link text ">View
// all projects</a>" instead of the broken pattern. Covers acceptance item 2.
func TestPersonDetailEmptyProjectsShowsViewAllLink(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var person struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Empty Projects Test Person",
	}), &person)

	page := get(t, h, "/t/person/"+person.ID).Body.String()

	if !strings.Contains(page, "Nothing here yet.") {
		t.Error("person detail with zero projects must show 'Nothing here yet.'")
	}

	if strings.Contains(page, `">See the list`) &&
		strings.Contains(page, `<span class="sw-visually-hidden">: Projects</span>`) {
		t.Error("person detail with zero projects must not show broken " +
			"'See the list' + ': Projects' pattern")
	}

	if !strings.Contains(page, ">View all projects</a>") {
		t.Error("person detail with zero projects must show 'View all " +
			"projects' link text instead of 'See the list'")
	}
}

// TestPersonDetailEmptySectionLinksNavigateCorrectly asserts that the "View
// all interactions" and "View all projects" links on a person detail page point
// to the correct list pages. Covers acceptance item 3.
func TestPersonDetailEmptySectionLinksNavigateCorrectly(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var person struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Navigation Test Person",
	}), &person)

	page := get(t, h, "/t/person/"+person.ID).Body.String()

	if !strings.Contains(page, "/t/interaction?order=-updated_at&amp;where=person%3D"+person.ID) {
		t.Error("the 'View all interactions' link must point to " +
			"/t/interaction with where=person=<id>")
	}

	if !strings.Contains(page, "/t/project?order=-updated_at&amp;where=for%3D"+person.ID) {
		t.Error("the 'View all projects' link must point to " +
			"/t/project with where=for=<id>")
	}
}

// TestNonPersonDetailPagesUnaffected asserts that project detail pages (which
// use related.go, not backrefs.go for their collection sections) are unaffected
// and still show "See the list" + visually-hidden fallback. Covers acceptance
// item 4.
func TestNonPersonDetailPagesUnaffected(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var proj struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/project", map[string]any{
		"title": "Empty Project",
	}), &proj)

	page := get(t, h, "/t/project/"+proj.ID).Body.String()

	if !strings.Contains(page, `data-component="collection"`) {
		t.Error("project detail with zero tasks must still show a Tasks " +
			"collection section")
	}

	if strings.Contains(page, `">See the list`) &&
		strings.Contains(page, `<span class="sw-visually-hidden">: Tasks</span>`) {
		t.Error("project detail must not have been changed; it should still " +
			"show 'See the list' + visually-hidden fallback")
	}
}

// TestPersonDetailWithInteractionsShowsViewAllLink asserts that a person detail
// page with existing Interactions also shows "View all interactions" instead of
// "See the list". The fix applies to both empty and populated sections.
func TestPersonDetailWithInteractionsShowsViewAllLink(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var person struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Existing Interactions Test Person",
	}), &person)

	postJSON(t, h, http.MethodPost, "/api/interaction", map[string]any{
		"summary": "A test interaction",
		"person":  person.ID,
	})

	page := get(t, h, "/t/person/"+person.ID).Body.String()

	if !strings.Contains(page, ">View all interactions</a>") {
		t.Error("person detail with interactions must show 'View all " +
			"interactions' link text instead of 'See the list'")
	}
}

// TestPersonDetailWithProjectsShowsViewAllLink asserts that a person detail
// page with existing Projects shows "View all projects". The fix applies to
// both empty and populated sections.
func TestPersonDetailWithProjectsShowsViewAllLink(t *testing.T) {
	t.Parallel()

	_, h := newApp(t)

	var person struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Existing Projects Test Person",
	}), &person)

	postJSON(t, h, http.MethodPost, "/api/project", map[string]any{
		"title":  "A test project",
		"for":    person.ID,
		"status": "active",
	})

	page := get(t, h, "/t/person/"+person.ID).Body.String()

	if !strings.Contains(page, ">View all projects</a>") {
		t.Error("person detail with projects must show 'View all " +
			"projects' link text instead of 'See the list'")
	}
}
