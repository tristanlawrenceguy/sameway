package server_test

import (
	"net/http"
	"strings"
	"testing"
)

// The button that adds one says what a person calls one, once: the type's
// name in words, or the name a person gave it, after a or an, with nothing
// hidden beside it to say the kind a second time.
func TestTheAddButtonSaysOneOfThemOnce(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	postJSON(t, h, http.MethodPost, "/api/types", map[string]any{"name": "team_standup", "title": "title",
		"fields": []map[string]any{{"name": "title", "type": "string"}}})
	postJSON(t, h, http.MethodPost, "/api/types/note", map[string]any{"label": "Journal entry"})
	for path, want := range map[string]string{
		"/t/task":         "Add a task",
		"/t/event":        "Add an event",
		"/t/team_standup": "Add a team standup",
		"/t/note":         "Add a Journal entry",
	} {
		page := get(t, h, path).Body.String()
		i := strings.Index(page, `class="sw-add"`)
		if i < 0 {
			t.Errorf("%s has no button to add one", path)
			continue
		}
		form := page[i : i+strings.Index(page[i:], "</form>")]
		if !strings.Contains(form, ">"+want+"</button>") {
			t.Errorf("%s: the button should say exactly %q:\n%s", path, want, form)
		}
	}
}
