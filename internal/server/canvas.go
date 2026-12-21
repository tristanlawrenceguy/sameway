package server

import (
	"cmp"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/blocks"
	"github.com/tristanlawrenceguy/sameway/internal/chat"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/ui"
	"github.com/tristanlawrenceguy/sameway/internal/web"
)

// canvasPage is the home page: the canvas, full width. Everything on it is a
// block, including the conversation, so any of it can be moved, restyled, or
// removed. The conversation also lives at /chat, so removing its block never
// locks anyone out.
func (s *Server) canvasPage(w http.ResponseWriter, r *http.Request) {
	if err := s.app.Chat.Available(); err != nil {
		s.page(w, r, "Home", s.part(ui.Alert{Kind: ui.Problem, Title: "This workspace is incomplete", Message: err.Error()}), pageOptions{})
		return
	}
	// Which tab: Home at /, or a canvas record at /c/<id>.
	canvas := r.PathValue("canvas")
	// A tab that is not there gets the site's own page saying so, with the
	// way on, not a bare not-found line; one the assistant just removed is
	// never reached, since the turn sends the person Home (chat.go).
	if !s.app.Chat.HasCanvas(canvas) {
		s.notFoundPage(w, r)
		return
	}
	s.seedChat(canvas)
	blocks, err := s.app.Store.List(records.BlockType, store.ListOptions{OrderBy: "position"})
	if err != nil {
		s.fail(w, err)
		return
	}
	blocks = records.OnCanvas(blocks, canvas)
	convo, err := s.conversationFor(r, records.CanvasPath(canvas))
	if err != nil {
		s.fail(w, err)
		return
	}
	convo.Arrival = arrivals(blocks, convo)
	convo.Measure, convo.Panes = measuring(r), chat.Panes(blocks)

	var b strings.Builder
	if convo.Notice != "" {
		b.WriteString(string(convo.Notice))
	}
	b.WriteString(string(s.tabBar(canvas)))
	b.WriteString(s.tidyOffer(r, canvas, blocks)) // canvas_tidy.go
	reg := split(blocks)
	main, left, right := reg.main, reg.left, reg.right
	// A workspace with nothing but the conversation shows just that, in the
	// middle of the page, the way every other assistant opens. Everything
	// else arrives because someone asked for it.
	solo := len(left) == 0 && len(right) == 0 && len(main) == 1 &&
		main[0].Fields["component"] == records.ComponentName

	// The conversation's own "Ask for anything" is the page's one empty
	// state; a second panel above it saying the page is empty was one more
	// thing to read before the box to type in.
	fmt.Fprintf(&b, `<div class="sw-page" data-layout="%s"%s>`, layoutName(solo), measurePage(r, "tab", canvas))
	b.WriteString(`<ol class="sw-plain sw-canvas" aria-label="Canvas">`)
	for _, blk := range main {
		b.WriteString(s.blockItem(blk, convo))
	}
	b.WriteString(`</ol></div>`)
	if convo.Activity != "" {
		b.WriteString(`<div class="sw-activity">` + string(convo.Activity) + `</div>`)
	}
	opts := pageOptions{JSONURL: "/api/block"}
	// The canvas is an application whether or not it has panes, so it keeps
	// the whole width and the same shape as panes come and go. Once it holds
	// anything, what is on it is the title; the tab's name stays in the outline.
	opts.Shell = "app"
	opts.QuietTitle = len(blocks) > 0
	opts.Left = s.pane("left", paneLabel("Left pane", left), left, convo)
	opts.Right = s.pane("right", paneLabel("Right pane", right), right, convo)
	opts.Header = s.strip("header", reg.header, convo)
	opts.Footer = s.strip("footer", reg.footer, convo)
	skipToLatest(&opts, convo.LatestID, b.String())
	s.page(w, r, s.tabName(canvas), template.HTML(b.String()), opts)
}

// blockItem renders one canvas block: the component, its span, its
// provenance rail, and its quiet control bar.
func (s *Server) blockItem(blk *store.Record, convo *conversation) string {
	v := s.canvasBlock(blk, convo)
	body := v.HTML
	if v.Component == records.ComponentName {
		body = s.chatBlock(blk, convo)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<li class="sw-block sw-reveal" data-block-id="%s" data-block-component="%s" data-actor="%s" data-frame="%s" data-tone="%s" data-size="%s" data-block-label="%s"`,
		v.ID, v.Component, v.Actor, v.Frame, v.Tone, v.Size, template.HTMLEscapeString(v.Label))
	if v.Changed != "" {
		fmt.Fprintf(&b, ` data-changed="%s"`, v.Changed)
		// Someone else's change glows in their colour.
		if v.Person > 0 {
			fmt.Fprintf(&b, ` data-person="%d"`, v.Person)
		}
	}
	if props, _ := blk.Fields["props"].(map[string]any); props != nil {
		if typeName, _ := props["type"].(string); typeName != "" {
			if dot := s.blockDot(convo, typeName); dot > 0 { // canvas_dot.go
				fmt.Fprintf(&b, ` data-dot="%d"`, dot)
			}
		}
	}
	if n := convo.Arrival[v.ID]; n > 0 {
		fmt.Fprintf(&b, ` data-arrival="%d"`, n)
	}
	b.WriteString(v.Editing) // a record's, as on its own page; see versions.go
	b.WriteString(measureAttr(blk, convo))
	fmt.Fprintf(&b, ` id="block-%s" style="--sw-span: %d; view-transition-name: block-%s; view-transition-class: sw-vt-item">`, v.ID, v.Span, v.ID)
	// At icon size the block is a glyph with its name, opening the whole
	// thing on its own page: everything is still reachable, in less room.
	if v.Size == "icon" {
		// A search's glyph opens the search page, where searching is.
		href := "/canvas/" + v.ID
		if v.Component == "search" {
			href = "/search"
		}
		fmt.Fprintf(&b, `<a class="sw-block__icon" href="%s" aria-label="%s"><span aria-hidden="true">%s</span></a></li>`, href, template.HTMLEscapeString(v.Label), template.HTMLEscapeString(v.Icon))
		return b.String()
	}
	// Provenance costs nothing on screen and is complete in the
	// accessibility tree. Sighted people got it from the glow when it
	// happened, and can get it again from the activity log.
	if v.Provenance != "" {
		fmt.Fprintf(&b, `<p class="sw-visually-hidden">%s</p>`, template.HTMLEscapeString(v.Provenance))
	}
	// A tone means something, so it is said, not only tinted: WCAG 1.4.1.
	if word := toneWords[v.Tone]; word != "" {
		fmt.Fprintf(&b, `<p class="sw-visually-hidden">%s</p>`, word)
	}
	b.WriteString(web.WithBlock(string(body), "block-"+v.ID))
	// In the bar along the top or bottom, a block keeps the way to its own
	// page, where Remove is: two controls there took a row of a phone's
	// header to themselves (regions.go, focus.go).
	remove := v.Remove
	if inBar(blk) {
		remove = ""
	}
	fmt.Fprintf(&b, `<div class="sw-bar sw-quiet">%s%s</div></li>`, v.Expand, remove)
	return b.String()
}

// canvasBlock gathers everything the page needs about one block.
func (s *Server) canvasBlock(b *store.Record, convo *conversation) canvasBlock {
	name, _ := b.Fields["component"].(string)
	props, _ := b.Fields["props"].(map[string]any)
	actor, _ := b.Fields["actor"].(string)
	if actor == "" {
		actor = "assistant"
	}
	createdBy, _ := b.Fields["created_by"].(string)
	if createdBy == "" {
		createdBy = actor
	}
	span := 6
	if v, ok := b.Fields["span"].(int64); ok && v >= 1 && v <= 12 {
		span = int(v)
	}
	who := blockWho(b)
	provenance := "Added by " + who[createdBy] + "."
	if actor != createdBy {
		provenance = "Added by " + who[createdBy] + ", edited by " + who[actor] + "."
	}
	// "Added by the workspace", heard before what a workspace begins with, said nothing.
	if provenance = strings.Replace(provenance, "Added by the workspace, e", "E", 1); createdBy == "system" && actor == createdBy {
		provenance = ""
	}

	// Glow only for what changed in the exchange just finished, or in the
	// last few seconds, so a marker never outlives the change it reports.
	changed := ""
	// What the workspace put there to begin with is not a change.
	if b.Fields["created_by"] == "system" {
	} else if inLastTurn(b.CreatedAt, convo) {
		changed = "added"
	} else if inLastTurn(b.UpdatedAt, convo) {
		changed = "updated"
	}
	// Removing is the one thing worth a control of its own. Anything else a
	// person wants changed, they ask for, which is faster than any form and
	// is the whole point of having an assistant on the page.
	editing := ""
	if name == recordComponent {
		// A record block edits the record: its editor posts to the record's
		// own props, and is given every field of it (recordEditFields).
		props, editing = s.resolveRecord(props)
	}
	if _, ok := blocks.Of(name); ok {
		props = s.resolve(name, props, b.ID, onCanvas(b, convo))
	}
	label := blockName(name, props)
	icon := name[:1]
	if c, p, ok := s.app.Registry.Resolve(name, props); ok {
		icon, props = cmp.Or(c.Manifest.Icon, icon), underPageTitle(c, p)
	}
	return canvasBlock{
		ID: b.ID, Component: name, Actor: actor, Changed: changed, Person: convo.People[b.ID], Span: span,
		Frame: str(b.Fields["frame"], "card"), Tone: str(b.Fields["tone"], "none"),
		Size: str(b.Fields["size"], "full"), Label: label, Icon: icon,
		Provenance: provenance, Editing: editing,
		HTML:   s.component(name, props) + s.recordEditFields(name, props) + nameEdit(name, props, convo),
		Expand: s.part(ui.Link{Href: "/canvas/" + b.ID, Label: "Expand", Context: label, Current: convo != nil && convo.FocusID == b.ID}),
		Remove: s.form(ui.Form{Action: "/canvas/" + b.ID + "/delete", Button: &ui.Button{Label: "Remove", Context: label, Variant: ui.Quiet}}),
	}
}

// turnIsFresh bounds how long a finished exchange keeps announcing itself.
// A slow model can take minutes to build a page, so the whole turn counts;
// but come back tomorrow and the canvas is calm.
const turnIsFresh = 2 * time.Minute

// inLastTurn reports whether a moment is one the person is plausibly
// watching: inside the exchange that just finished, or in the last few
// seconds. A glow that outlives its change would be chrome again.
func inLastTurn(ts time.Time, convo *conversation) bool {
	if time.Since(ts) < 10*time.Second {
		return true
	}
	if convo.LastTurn.IsZero() || convo.TurnEnd.Before(convo.LastTurn) {
		return false
	}
	if time.Since(convo.TurnEnd) > turnIsFresh {
		return false
	}
	return !ts.Before(convo.LastTurn) && !ts.After(convo.TurnEnd.Add(2*time.Second))
}

// str reads a string field, falling back when the workspace's schema does
// not define it.
func str(v any, fallback string) string {
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return fallback
}

type canvasBlock struct {
	ID        string
	Component string
	Actor     string
	Changed   string
	Person    int
	Span      int
	Frame     string
	Tone      string
	// Size is full, compact or icon; Label and Icon are what an icon-sized
	// block shows: the glyph, and the name assistive technology gets.
	Size, Label, Icon string
	Provenance        string
	HTML              template.HTML
	Expand            template.HTML
	Remove            template.HTML
	// Editing is what a record block tells the inline editor, the same as
	// the record's own page: where a save goes and what it showed.
	Editing string
}

// canvasDelete is a person removing a block; it is logged as a human action.
func (s *Server) canvasDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rec, err := s.app.Store.Get(records.BlockType, id)
	if err != nil {
		s.failed(w, r, "Not removed", err, "/")
		return
	}
	name, _ := rec.Fields["component"].(string)
	props, _ := rec.Fields["props"].(map[string]any)
	what := records.Summarise(name, props)
	undo, _, err := s.apply(r, records.Change{Action: "removed", Component: name, ID: id, Detail: what}, records.Op{Type: records.BlockType, ID: id})
	if err != nil {
		s.failed(w, r, "Not removed", err, "/")
		return
	}
	// Its own page is gone with it.
	back := web.BackOf(r, "/")
	if strings.HasPrefix(back, "/canvas/"+id) {
		back = "/"
	}
	s.tellAt(w, r, outcome{Title: "Removed", Text: capitalize(what) + " is removed.", Undo: undo}, back)
}
