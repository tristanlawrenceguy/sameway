package server_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestDebugHrefs(t *testing.T) {
	_, h := newApp(t)

	var person struct{ ID string }
	decode(t, postJSON(t, h, http.MethodPost, "/api/person", map[string]any{
		"name": "Nav Debug Person",
	}), &person)

	page := get(t, h, "/t/person/"+person.ID).Body.String()

	lines := strings.Split(page, "\n")
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "href=") && (strings.Contains(lower, "interaction") || strings.Contains(lower, "project")) {
			t.Log(strings.TrimSpace(line))
		}
	}

	// Also check for the View all text and its context
	for _, line := range lines {
		if strings.Contains(line, "View all") {
			t.Log("VIEW ALL LINE: " + strings.TrimSpace(line))
		}
	}
}
