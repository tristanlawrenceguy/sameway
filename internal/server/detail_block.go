package server

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/relate"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/trim"
	"github.com/tristanlawrenceguy/sameway/internal/ui"
)

// recordBlock is the record itself on its page (detailPage, views.go):
// its text, its fields, and what can be done with it, in the one element
// the inline editor edits. here is what the address asked to be shown.
func (s *Server) recordBlock(r *http.Request, t *schema.Type, rec *store.Record, here []string) string {
	var b strings.Builder
	// Just added and not yet saved: Cancel takes the adding back (add.go).
	discard := ""
	if added := r.URL.Query().Get("added"); added != "" && rec.UpdatedAt.Equal(rec.CreatedAt) {
		discard = ` data-discard="/t/` + t.Name + `/` + rec.ID + `/discard?added=` + template.URLQueryEscaper(added) + `"`
	}
	// The Edit button the inline editor adds is named for what it edits,
	// the record by its title, as a block on the canvas is (09-edit.js).
	editable := editing(t, rec) // see versions.go
	if t.Name == records.ActivityType || t.Kept {
		editable = langOf(rec)
	}
	fmt.Fprintf(&b, `<div class="sw-dl-block" data-block-id="%s" data-block-label="%s"%s%s>`, rec.ID, template.HTMLEscapeString(trim.Title(s.title(t, rec))), editable, discard)
	// The record's text comes first and reads as a document, under the
	// title and before its other fields; structured text keeps what was
	// written on the element so the inline editor edits the source.
	// What it says is chosen as the canvas chooses it (record_says.go).
	textField, shownFields := s.says(t, rec)
	if f, ok := t.Field(textField); ok {
		// A recording's transcript is shown once, under its player, at
		// its times; Edit still opens it as text.
		if val := s.display(*f, rec.Fields[f.Name]); t.Name != FileType || len(s.media.Heard(rec)) == 0 {
			fmt.Fprintf(&b, `<div class="sw-prose sw-detail__body" data-prop="%s" data-source="%s" data-prose-level="2">%s</div>`, f.Name, template.HTMLEscapeString(val), bodyHTML(rec, val))
		}
	}
	// The list leaves out what the heading and the chips above it have
	// already said, so the page says each thing once; ?show=fields brings
	// the whole record back except for those already-in-chips fields.
	var items []any
	for _, f := range shownFields {
		items = append(items, s.fieldItem(t, f, rec.Fields[f.Name], s.fieldSays(f, rec)))
	}
	// An entry in the log says what happened, not what it stores.
	if t.Name == records.ActivityType {
		items = s.activityFacts(rec) // activity_page.go
	}
	if len(items) > 0 {
		b.WriteString(string(s.component("fields", map[string]any{"items": items})))
	}
	// The way back out, when the address is what opened the whole record.
	b.WriteString(s.fewer("/t/"+t.Name+"/"+rec.ID, FieldsPart, "fields of "+s.title(t, rec), here))
	b.WriteString(s.recordActions(r, t, rec))
	b.WriteString(`</div>`)
	return b.String()
}

// recordActions is what a record's page offers to do with it, under its
// fields: a habit's standing, an action's Run, a change's Undo, and
// Delete with the fields to edit.
func (s *Server) recordActions(r *http.Request, t *schema.Type, rec *store.Record) string {
	var b strings.Builder
	// A habit's page is where it stands: its row, the best run, a chart.
	if t.Name == HabitType {
		b.WriteString(string(s.habitSection(rec)))
	}
	// Deleting is one step, because it can be taken back: the record goes
	// with everything it had into the activity log, and the listing the
	// person lands on offers to put it back. No page asks "are you sure".
	// An action is a button; its own page has that button.
	if t.Name == records.ActionType {
		title := s.title(t, rec)
		b.WriteString(string(s.form(ui.Form{Action: "/act/" + rec.ID, From: relate.Page(t.Name, rec.ID), Button: &ui.Button{Label: "Run " + trimLabel(title), Variant: ui.Primary}})))
	}
	// A change in the log is taken back from its own page too.
	if t.Name == records.ActivityType && s.app.Records.Undoable(rec) {
		b.WriteString(string(s.form(ui.Form{Action: "/activity/" + rec.ID + "/undo", From: relate.Page(t.Name, rec.ID), Button: &ui.Button{Label: "Undo", Variant: ui.Secondary}})))
	}
	// The record's one press, done or pinned or whatever its yes-or-no
	// field is, sits under the title; Delete keeps to the quiet bar. The
	// log, and a kept kind such as a payment, are Sameway's: never edited
	// or deleted, on a page as over the API, so neither is offered.
	if t.Name != records.ActivityType && !t.Kept {
		b.WriteString(`<div class="sw-bar sw-quiet">` + s.handoff(r, relate.Page(t.Name, rec.ID)) + string(s.form(ui.Form{Action: "/t/" + t.Name + "/" + rec.ID + "/delete", Button: &ui.Button{Label: "Delete " + t.DisplayLabel(false), Variant: ui.Quiet}})) + `</div>`)
		b.WriteString(s.editFields(t, rec))
	}
	return b.String()
}
