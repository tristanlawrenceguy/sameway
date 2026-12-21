package server

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/blocks"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/trim"
	"github.com/tristanlawrenceguy/sameway/internal/ui"
)

// Popping a block out: the same block, given the whole middle of the page.
//
// Nothing is moved or copied to do it. The block stays exactly where it is
// on the canvas; this is another way of looking at it, at its own URL, so a
// person can send it to someone and an agent can ask for it directly. A
// component that has more to show at that size is asked for its fullest
// form, and one that has not simply arrives larger.
func (s *Server) focusPage(w http.ResponseWriter, r *http.Request) {
	rec, err := s.app.Store.Get(records.BlockType, r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	name, _ := rec.Fields["component"].(string)
	raw, _ := rec.Fields["props"].(map[string]any)
	comp, props, ok := s.app.Registry.Resolve(name, raw)
	if !ok {
		s.fail(w, err)
		return
	}
	convo, err := s.conversationFor(r, "/canvas/"+rec.ID)
	if err != nil {
		s.fail(w, err)
		return
	}

	convo.FocusID = rec.ID

	if comp.Manifest.Name == recordComponent {
		// The record's own words, so the page is named after them and the
		// expanded block shows them.
		props, _ = s.resolveRecord(props)
	}
	if comp.Manifest.Name == calendarComponent {
		// The block's own page takes ?month= and ?day= so the months and
		// days either side are a link away, and the calendar comes back to
		// this page for them.
		if m, d := r.URL.Query().Get("month"), r.URL.Query().Get("day"); m != "" || d != "" {
			props = withMonth(props, m, d)
		}
	}
	if _, ok := blocks.Of(comp.Manifest.Name); ok {
		// Its own page: a person narrows, sorts and moves through months
		// here, in its address.
		props = s.resolve(comp.Manifest.Name, props, rec.ID, &blocks.Page{Path: r.URL.Path, Query: r.URL.Query(), Own: true, Change: !convo.LookOnly})
	}
	body := s.expanded(comp.Manifest.Name, props, convo)

	var b strings.Builder
	b.WriteString(`<div class="sw-focus"` + measurePage(r, "focus", "") + `>`)
	b.WriteString(string(s.part(ui.Link{Href: records.BlockPlace(canvasOf(rec.Fields), rec.ID), Label: "Back to " + s.tabName(canvasOf(rec.Fields)), Context: "where this is", Look: ui.LookButton})))
	// The block's own page wears its list's colour, as the block does on
	// the canvas.
	dot := ""
	if typeName, _ := props["type"].(string); typeName != "" {
		if n := s.dotOf(typeName); n > 0 {
			dot = fmt.Sprintf(` data-dot="%d"`, n)
		}
	}
	// A list or a calendar can be taken away as it is shown; see export_all.go.
	b.WriteString(`<div class="sw-focus__body"` + dot + focusMeasured(r, rec) + `>` + string(body) + string(s.exchange.BlockExport(comp.Manifest.Name, props)) + `</div>`)
	b.WriteString(s.focusRemove(rec, blockName(name, raw), convo))
	b.WriteString(`</div>`)

	// The block is the page now, so the panes leave it out: shown twice, it
	// would be two landmarks with one name.
	var others []*store.Record
	for _, blk := range s.canvasBlocks() {
		if blk.ID != rec.ID {
			others = append(others, blk)
		}
	}
	reg := split(others)
	left, right := reg.left, reg.right
	name, own := title(comp.Manifest.Name, props)
	s.page(w, r, name, template.HTML(b.String()), pageOptions{
		// When the block already says what it is (a calendar's caption, a
		// card's title), the page heading would say it a second time. It
		// stays in the outline for anyone navigating by headings, and off
		// the screen for everyone else.
		QuietTitle: own,
		JSONURL:    "/api/block/" + rec.ID,
		Left:       s.pane("left", "History", left, convo),
		Right:      s.pane("right", "Alongside", right, convo),
	})
}

// expanded renders a component at its fullest, when it has one.
func (s *Server) expanded(name string, props map[string]any, convo *conversation) template.HTML {
	if name == records.ComponentName {
		out, err := s.app.Registry.RenderSlot(name, props, convo.Body)
		if err == nil {
			return out
		}
	}
	comp, ok := s.app.Registry.Get(name)
	if !ok {
		return s.component(name, props)
	}
	full := map[string]any{}
	for k, v := range props {
		full[k] = v
	}
	if comp.HasProp("level") {
		full["level"] = int64(2)
	}
	// The fullest detail the component has: page where it offers one, full
	// where that is as far as it goes (a collection).
	if comp.HasProp("detail") {
		for _, d := range []string{"page", "full"} {
			full["detail"] = d
			if out, err := comp.Render(full); err == nil {
				return out
			}
		}
		delete(full, "detail")
		if d, ok := props["detail"]; ok {
			full["detail"] = d
		}
	}
	if out, err := comp.Render(full); err == nil {
		return out
	}
	return s.component(name, props)
}

// title names the expanded page after what the block actually says, so the
// browser tab and the heading are about the thing, not about the software.
// The second return says whether the name came from the block's own words,
// which is also whether the block is already showing them.
func title(name string, props map[string]any) (string, bool) {
	for _, key := range []string{"caption", "title", "label", "text"} {
		if v, ok := props[key].(string); ok && strings.TrimSpace(v) != "" {
			return trim.Title(v), true
		}
	}
	return strings.ToUpper(name[:1]) + name[1:], false
}

// focusRemove is Remove on a block's own page: taking it off its page is
// here too, and for a block in the header or footer bar only here. One
// Undo brings it back. Someone who may only look is not offered it.
func (s *Server) focusRemove(rec *store.Record, label string, convo *conversation) string {
	if convo.LookOnly {
		return ""
	}
	return `<div class="sw-bar">` + string(s.form(ui.Form{Action: "/canvas/" + rec.ID + "/delete", From: records.CanvasPath(canvasOf(rec.Fields)),
		Button: &ui.Button{Label: "Remove", Context: label, Variant: ui.Quiet}})) + `</div>`
}
