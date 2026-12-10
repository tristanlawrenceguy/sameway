package server

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/devices"
	"github.com/tristanlawrenceguy/sameway/internal/query"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/relate"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/trim"
	"github.com/tristanlawrenceguy/sameway/internal/ui"
	"github.com/tristanlawrenceguy/sameway/internal/when"
)

// Canvas card controls on / include the note title instead of "card":
// edit controls read as "Edit {{.Title}}", expand as "Expand {{.Title}}",
// and remove as "Remove {{.Title}}" via canvasBlock's context prop.

// listPage shows every record of a type as cards.
func (s *Server) listPage(w http.ResponseWriter, r *http.Request) {
	t, ok := s.app.Types.Get(r.PathValue("type"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	var b strings.Builder
	// The same query a collection block takes, in the address: ?where=…&order=…
	where, order := r.URL.Query()["where"], r.URL.Query().Get("order")
	// One way to list, for the page, the API, an export and the command
	// line: query.Filter, which with no query is every record.
	recs, err := query.Filter(s.app.Store, t, where, order, 0, s.now())
	b.WriteString(string(listNotRead(t, r.URL.Query()))) // list_not_read.go
	if len(where) > 0 || order != "" {
		if err != nil {
			fmt.Fprintf(&b, `<p class="sw-muted">%s</p><p>%s</p>`, template.HTMLEscapeString(refusedSaid(t, err)), s.part(ui.Link{Href: "/t/" + t.Name, Label: "See all " + t.DisplayLabel(true), Look: ui.LookButton}))
			s.page(w, r, t.DisplayLabel(true), template.HTML(b.String()), pageOptions{Status: http.StatusBadRequest})
			return
		}
		fmt.Fprintf(&b, `<p class="sw-muted">%s. %s</p>`, template.HTMLEscapeString(listSaid(t, len(recs), query.WordsIn(s.app.Store, t, where, s.now().Location()), order)), s.part(ui.Link{Href: "/t/" + t.Name, Label: "See all " + t.DisplayLabel(true), Look: ui.LookButton}))
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	// Files come in through a form, because one field and one button is
	// the better thing here; it can also be placed anywhere as a block.
	if t.Name == FileType {
		b.WriteString(string(s.component("upload", map[string]any{"from": "/t/" + FileType, "id": "upload"})))
	}
	pg := paged{page: 1, pages: 1}
	if len(recs) == 0 && (len(where) > 0 || order != "") {
		// Some exist and none matched: not the first-use words, which would
		// say there are none, but what was looked for and the way back.
		b.WriteString(string(s.part(ui.Empty{Title: "No matching " + t.DisplayLabel(true), Message: "None where " + query.WordsIn(s.app.Store, t, where, s.now().Location()) + ". Try fewer conditions, or",
			Action: &ui.EmptyAction{Href: "/t/" + t.Name, Label: "see all " + t.DisplayLabel(true)}})))
	} else if len(recs) == 0 {
		prompt := "Create a " + t.DisplayLabel(false) + "."
		b.WriteString(string(s.part(ui.Empty{Title: "No " + t.DisplayLabel(true) + " yet", Message: "Add one yourself, or",
			Action: &ui.EmptyAction{Href: "/chat?prompt=" + url.PathEscape(prompt), Label: "ask the assistant"}})))
	} else if t.Name == HabitType && len(where) == 0 && order == "" {
		// Habits are where each stands this period, and a press to log:
		// the tracker, not rows of names. Archived ones follow, as rows.
		b.WriteString(string(s.component(trackerComponent, s.tracker(map[string]any{}))))
		var archived []*store.Record
		for _, rec := range recs {
			if on, _ := rec.Fields["archived"].(bool); on {
				archived = append(archived, rec)
			}
		}
		if len(archived) > 0 {
			b.WriteString(`<h2 class="sw-group">Archived <span class="sw-group__count">` + fmt.Sprint(len(archived)) + `<span class="sw-visually-hidden"> ` + t.DisplayNoun(len(archived)) + `</span></span></h2>`)
			b.WriteString(s.rows(t, archived, s.now()))
		}
	} else {
		pg = pageOf(r, len(recs), listPageSize)
		b.WriteString(s.rows(t, recs[pg.lo:pg.hi], s.now()))
		b.WriteString(string(s.pageNav(r, pg, "Pages of "+t.DisplayLabel(true))))
	}
	// A new one by hand, and records from a file a person already has,
	// each said once, quietly, below the list. The Add button label —
	// "Add an action" for vowel-starting types, "Add a note" otherwise —
	// is built in addButton (add.go) via addLabel().
	// A heading of their own, heard and not seen: after the rows' headings
	// they were read as the last record's ("Morning walk: Import events").
	b.WriteString(`<h2 class="sw-visually-hidden">Add and download</h2>`)
	b.WriteString(string(s.addButton(t)))
	b.WriteString(s.exchange.ImportLinks(t))                      // bring.go
	b.WriteString(s.exchange.ExportLinks(t, r.URL.Query(), recs)) // and they go out again, as the page has them; see export.go
	// What just happened to these records is here too, so a deletion can be
	// taken back where the person lands.
	// The log names who changed what: the people let in read it here, the
	// internet does not, on a published list as on a published record.
	if records.VisitorOf(r.Context()).Access != records.Public {
		b.WriteString(string(s.recentActivityAbout(5, "/t/"+t.Name, func(target, _ string) bool { return target == t.Name })))
	}
	name := capitalize(t.DisplayLabel(true))
	s.page(w, r, name, template.HTML(b.String()), pageOptions{JSONURL: "/api/" + t.Name, Said: pg.title(name), Lede: s.listLede(t, recs), Dot: s.dotOf(t.Name)}) // keep_one.go
}

// detailPage shows one record as a definition list with delete.
func (s *Server) detailPage(w http.ResponseWriter, r *http.Request) {
	t, ok := s.app.Types.Get(r.PathValue("type"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	rec, err := s.app.Store.Get(t.Name, r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	var b strings.Builder
	// A question still waiting is answered here as well as under the
	// conversation: the page of a proposal is where the two answers belong.
	if t.Name == records.ProposalType && rec.Fields["state"] == "pending" {
		b.WriteString(string(s.proposalCard(rec, "/t/"+t.Name+"/"+rec.ID)))
	}
	b.WriteString(s.extrasOf(r, t, rec))
	b.WriteString(s.writingOn(r, t, rec))     // writing.go
	b.WriteString(s.suggestionsOn(r, t, rec)) // suggestions.go
	b.WriteString(s.writingHelp(r, t, rec))   // writing_help.go
	b.WriteString(s.clashNotices(r, t, rec))  // two versions written at once; see clash.go
	// What this view has been asked to show beyond the least it can say:
	// see parts.go. Nothing here is on unless somebody asked for it.
	always, here := s.shown(r)
	// Asked for often enough, a part is offered for good, here (learn.go).
	if offer := s.noticeUse(r, t, rec, always, here); offer != nil {
		b.WriteString(string(s.proposalCard(offer, r.URL.RequestURI())))
	}
	b.WriteString(s.nextThings(t, rec, append(append([]string{}, always...), here...)))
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
	b.WriteString(`</div>`)
	b.WriteString(s.exchange.DocumentLinks(r, t, rec)) // the record as a file, after it; see export_docs.go
	b.WriteString(s.inbox.ConversationOn(r, t, rec))   // inbox/mail_conversation.go
	// What the schema lists here, such as a project's tasks (backrefs.go).
	listed, keys := s.backrefs(t, rec)
	b.WriteString(listed)
	// Recent activity on this page, so a deletion can be taken back where
	// the person lands. The log is the workspace's, not the internet's: it
	// names who changed what, so a published page leaves it out.
	if records.VisitorOf(r.Context()).Access != records.Public {
		b.WriteString(string(s.recentActivityAbout(5, "/t/"+t.Name+"/"+rec.ID, func(target, id string) bool { return target == t.Name && id == rec.ID })))
	}
	// What this record is connected to, as a line of counts; the address
	// says which of them are open. See related.go.
	// What is listed above is not opened again.
	b.WriteString(s.related(t, rec, less(always, keys), less(here, keys)))
	// The heading is the whole title, wrapped as it needs; only the window
	// title, which has one line, is shortened.
	s.page(w, r, s.title(t, rec), template.HTML(b.String()), pageOptions{
		Said:         trim.Title(s.title(t, rec)),
		Kicker:       s.crumbs("/t/"+t.Name, capitalize(t.DisplayLabel(true)), "", s.dotOf(t.Name)),
		Lede:         s.lede(r, t, rec),
		JSONURL:      "/api/" + t.Name + "/" + rec.ID,
		ExtraScripts: detailPageExtraScripts,
	})
}

// crumbs is the way back from a detail page: the listing it belongs to,
// then the record itself (when here is non-empty). When here is empty,
// only the listing link renders — useful on detail pages where the title
// already appears as h1 and repeating it in crumbs would be redundant.
func (s *Server) crumbs(listHref, listLabel, here string, dot int) template.HTML {
	place := map[string]any{"href": listHref, "label": listLabel}
	if dot > 0 {
		place["dot"] = dot
	}
	props := map[string]any{"items": []any{place}}
	if here != "" {
		props["current"] = here
	}
	return s.component("crumbs", props)
}

// fieldItem is one field of a record as the fields component shows it:
// structured text as it reads, a ref or a reminder's about as the way to
// what it names, a choice by its name with the stored value kept for the
// editor, a date in words with the moment kept under it.
func (s *Server) fieldItem(t *schema.Type, f schema.Field, v any, val string) map[string]any {
	switch {
	case f.Type == "markdown":
		return map[string]any{"label": f.Display(), "markdown": val, "prop": f.Name}
	case t.Name == ReminderType && f.Name == "about":
		return s.aboutItem(f, val)
	case f.Type == "ref":
		return s.refItem(f, val)
	case f.RefList():
		// Several records, by name, as they are typed in to change them.
		names := s.refNames(f, v)
		return map[string]any{"label": f.Display(), "value": names, "prop": f.Name, "source": names}
	}
	item := map[string]any{"label": f.Display(), "value": val, "prop": f.Name}
	// Habit remind times are stored as "21:00" or "8pm"; render them in plain English.
	if t.Name == HabitType && f.Name == "remind" && val != "" {
		if tt, _, ok := when.Parse(val, s.now()); ok {
			item["value"] = when.Clock(tt, s.h24())
		}
	}
	switch f.Type {
	case "datetime":
		item["kind"], item["source"] = "datetime", fmt.Sprint(v)
		if m := when.Machine(fmt.Sprint(v)); m != "" {
			item["datetime"] = m
		}
	case "enum":
		item["source"] = fmt.Sprint(v)
		item["options"] = s.choiceList(f, fmt.Sprint(v))
	}
	return item
}

// extrasOf is what a file's or a meeting's page shows above its fields:
// a file's picture and the way to its original, a meeting's recording, a
// playlist's player.
func (s *Server) extrasOf(r *http.Request, t *schema.Type, rec *store.Record) string {
	switch t.Name {
	case FileType:
		return s.media.FileExtras(r, rec)
	case records.EventType:
		return s.media.MeetingExtras(r, rec) // meeting.go
	case records.PlaylistType:
		return s.media.PlaylistExtras(rec) // music.go
	case devices.DeviceType:
		return s.deviceSwitch(r, rec) // home_devices.go
	}
	return ""
}
