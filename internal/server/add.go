package server

import (
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/relate"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/ui"
)

// A person can make a record by hand. Everything else about a record is
// edited where it is (editfields.go), so making one is a single press: a
// new record with a name to change, open in its editor on its own page.
// Before this, an empty list could only say "ask the assistant", which on
// a first run, with no model connected yet, led nowhere.

// addButton is the press that makes a new record of t, quiet under the
// list, beside the way to import them.
func (s *Server) addButton(t *schema.Type) template.HTML {
	if t.Internal || t.Kept || t.Name == FileType {
		return ""
	}
	return s.form(ui.Form{Action: "/t/" + t.Name + "/add", Class: "sw-add",
		Button: &ui.Button{Label: addLabel(schema.Words(t.Name)), Variant: ui.Secondary}})
}

// addRecord makes a new record with its name to change, and opens it for
// editing. What the type requires beyond a name is the person's to fill
// in; if the type will not take a record with a name alone, it says why.
func (s *Server) addRecord(w http.ResponseWriter, r *http.Request) {
	t, ok := s.app.Types.Get(r.PathValue("type"))
	list := "/t/" + r.PathValue("type")
	if !ok || t.Internal {
		s.failed(w, r, "Not added", errNoType(r.PathValue("type")), "/")
		return
	}
	fields := map[string]any{}
	if name := titleField(t); name != "" {
		fields[name] = "New " + t.DisplayLabel(false)
	}
	rec, act, err := records.WriteAs(s.app.Store, s.who(r), "created", t.Name, "", fields)
	if err != nil {
		s.failed(w, r, "Not added", err, list)
		return
	}
	// #edit opens the editor on arrival (10-edit-fields.js); added names the
	// entry that made it, so Cancel before a first Save can take it back.
	http.Redirect(w, r, list+"/"+rec.ID+"?added="+url.QueryEscape(act)+"#edit", http.StatusSeeOther)
}

// discard is Cancel on a record added a moment ago and never saved: the
// person changed their mind, so the adding is taken back, the way Undo
// would, and they return to the list with nothing new in it. A record that
// has been saved since is left alone.
func (s *Server) discard(w http.ResponseWriter, r *http.Request) {
	t, rec := r.PathValue("type"), r.PathValue("id")
	back := relate.Page(t, rec)
	got, err := s.app.Store.Get(t, rec)
	entry, err2 := s.app.Store.Get(records.ActivityType, r.FormValue("added"))
	if err != nil || err2 != nil || !got.UpdatedAt.Equal(got.CreatedAt) ||
		entry.Fields["action"] != "created" || entry.Fields["target_id"] != rec {
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	if err := s.app.Records.UndoAs("human", entry.ID); err != nil {
		http.Redirect(w, r, back, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/t/"+t, http.StatusSeeOther)
}

// titleField is the field a record of t is named by.
func titleField(t *schema.Type) string {
	if t.Title != "" {
		return t.Title
	}
	for _, f := range t.Fields {
		if f.Type == "string" {
			return f.Name
		}
	}
	return ""
}

// addLabel builds a button label for adding records: "Add an action" or
// "Add a note". Every type gets an indefinite article ("a"/"an"), whether
// its name is one word (task → "Add a task") or many (meeting notes template
// → "Add a meeting notes template"). Trimmed to three words only when the
// original name fits in two, so the full label stays at most three.
func addLabel(name string) string {
	var label string
	if strings.HasPrefix(strings.ToLower(name), "a") ||
		strings.HasPrefix(strings.ToLower(name), "e") ||
		strings.HasPrefix(strings.ToLower(name), "i") ||
		strings.HasPrefix(strings.ToLower(name), "o") ||
		strings.HasPrefix(strings.ToLower(name), "u") {
		label = "Add an " + name
	} else {
		label = "Add a " + name
	}
	if len(strings.Fields(name)) == 1 {
		return trimLabel(label)
	}
	return label
}

type errNoType string

func (e errNoType) Error() string { return "there is no kind of record called " + string(e) }
