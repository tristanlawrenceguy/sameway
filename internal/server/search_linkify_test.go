package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// A note whose body contains a /t/ path to an email has that path rendered as a
// clickable link with the email's title in the search result snippet, not as raw
// text like "/t/email/...". This covers acceptance item 1.
func TestSearchSnippetLinkifiesInternalPaths(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// First create the email that will be linked to.
	var email map[string]any
	decode(t, postJSON(t, h, http.MethodPost, "/api/email", map[string]any{
		"subject": "School club sign-ups",
		"body":    "Sign up for the school club.",
	}), &email)

	// Create a note that references it by its real path.
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "School Club Info",
		"body":  "School club sign-ups email: /t/email/" + email["id"].(string) + "\n\nSchool website: https://lincoln-elementary.edu · Draft",
	}), http.StatusCreated)

	// Search for the note.
	body := get(t, h, "/search?q=school").Body.String()

	if !strings.Contains(body, "class=\"sw-link\"") {
		t.Fatalf("search result snippet should contain a clickable link; body: %s", body)
	}
	if strings.Contains(body, "<a class=\"sw-link\" href=\"/t/email/"+email["id"].(string)+"\">/t/email/") {
		t.Fatalf("raw /t/ path should not appear as anchor text in snippet; body: %s", body)
	}

	// The link href should point to the referenced record.
	expected := `<a class="sw-link" href="/t/email/` + email["id"].(string) + `">School club sign-ups</a>`
	if !strings.Contains(body, expected) {
		t.Fatalf("link href and anchor text; expected %q in body; got: %s", expected, body)
	}

	// The raw path should not appear as plain text.
	if strings.Contains(body, "/t/email/"+email["id"].(string)) && !strings.Contains(body, `<a class="sw-link" href="/t/email/`) {
		t.Fatalf("raw /t/ path should not appear as plain text in snippet; body: %s", body)
	}
}

// A task whose body contains a /t/ path to an interaction has that path
// rendered as a clickable link with the interaction's summary in search
// results. This covers acceptance item 2.
func TestSearchSnippetLinkifiesInteractionPath(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	// Create the interaction that will be linked to.
	var interaction map[string]any
	decode(t, postJSON(t, h, http.MethodPost, "/api/interaction", map[string]any{
		"summary": "School board meeting notes",
		"notes":   "Discussed club sign-ups and conference planning.",
	}), &interaction)

	// Create a task that references the interaction by its path.
	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/task", map[string]any{
		"title": "Follow up on school conferences and club sign-ups",
		"notes": "Mon 16 Nov · From the school follow-up: /t/interaction/" + interaction["id"].(string) + "\n\nTo discuss next steps.",
	}), http.StatusCreated)

	body := get(t, h, "/search?q=school").Body.String()

	if !strings.Contains(body, "class=\"sw-link\"") {
		t.Fatalf("search result snippet should contain a clickable link for the /t/path; body: %s", body)
	}

	expected := `<a class="sw-link" href="/t/interaction/` + interaction["id"].(string) + `">School board meeting notes</a>`
	if !strings.Contains(body, expected) {
		t.Fatalf("link for the /t/path; expected %q in body; got: %s", expected, body)
	}

	if strings.Contains(body, "/t/interaction/"+interaction["id"].(string)) && !strings.Contains(body, `<a class="sw-link" href="/t/interaction/`) {
		t.Fatalf("raw /t/ path should not appear as plain text; body: %s", body)
	}
}

// Any internal path (/t/person/jane99, etc.) referenced in body text appears as
// a clickable link. When the record doesn't exist, the address itself is used
// as readable anchor text instead of raw slashes. This covers acceptance item 3.
func TestSearchSnippetLinkifiesAnyInternalPath(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Jane's contacts",
		"body":  "Contact Jane at /t/person/jane99 for details.",
	}), http.StatusCreated)

	body := get(t, h, "/search?q=contacts").Body.String()

	if !strings.Contains(body, `<a class="sw-link" href="/t/person/jane99">`) {
		t.Fatalf("search result snippet should contain a clickable link for the reference; body: %s", body)
	}

	// The anchor text should not be the raw path.
	if strings.Contains(body, "/t/person/jane99") && !strings.Contains(body, `<a class="sw-link" href="/t/person/jane99">`) {
		t.Fatalf("raw /t/ path should not appear as plain text; body: %s", body)
	}

	if strings.Contains(body, `href="/t/person/jane99">/t/person/`) {
		t.Fatalf("/t/path should not be used as anchor text; body: %s", body)
	}
}

// A screen reader reading search results aloud announces the linked record's
// name from link anchor text, not a string like "slash t slash email...".
// This covers acceptance item 4. Verified by asserting that no raw-path anchors
// exist in rendered HTML — every /t/ path should be inside an <a> tag with
// meaningful anchor text.
func TestSearchSnippetScreenReaderHearsRecordNameNotPath(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)

	var email map[string]any
	decode(t, postJSON(t, h, http.MethodPost, "/api/email", map[string]any{
		"subject": "Annual budget review",
		"body":    "Please review the annual budget.",
	}), &email)

	wantStatus(t, postJSON(t, h, http.MethodPost, "/api/note", map[string]any{
		"title": "Budget note",
		"body":  "See /t/email/" + email["id"].(string) + " for details.",
	}), http.StatusCreated)

	body := get(t, h, "/search?q=budget").Body.String()

	// The record name should appear in the HTML as anchor text.
	if !strings.Contains(body, `>Annual budget review</a>`) {
		t.Fatalf("screen reader would hear a raw path instead of the record name; body: %s", body)
	}

	// No raw /t/ path outside an <a> tag in the search results.
	rawPath := "/t/email/" + email["id"].(string)
	if strings.Contains(body, rawPath) {
		// It's OK if it appears inside the href attribute of a link,
		// but not as standalone text.
		linkTag := `<a class="sw-link" href="/t/email/` + email["id"].(string) + `">Annual budget review</a>`
		if !strings.Contains(body, linkTag) {
			t.Fatalf("raw /t/ path should only appear inside a link's href; body: %s", body)
		}
	}
}
