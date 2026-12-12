package server

import (
	"html/template"

	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/trim"
)

// Tabs are canvases. Home is the first, at /; every canvas record is one
// more tab at /c/<id>, with blocks of its own. Switching tabs is a page
// navigation, like everything else here, so the bar is a list of links and
// needs no script; and it only appears once there is a second tab, because
// a bar with one tab is chrome saying nothing.

// tabBar renders the list of canvases with the current one marked, or
// nothing when Home is the only one.
func (s *Server) tabBar(current string) template.HTML {
	canvases := s.app.Chat.Canvases()
	if len(canvases) < 2 {
		return ""
	}
	var items []any
	for _, c := range canvases {
		items = append(items, map[string]any{"href": c.Path, "label": trim.Title(c.Name), "current": c.ID == current})
	}
	return s.component("tabs", map[string]any{"label": "Canvases", "items": items})
}

// tabName is what a tab's page is called, in its window title and its
// heading: its own name, so Home, Garden and Money are told apart. It used
// to be Canvas while there was only the one, a word nobody uses for the
// page they open first.
func (s *Server) tabName(canvas string) string {
	for _, c := range s.app.Chat.Canvases() {
		if c.ID == canvas && c.Name != "" {
			return c.Name
		}
	}
	return "Home"
}

// seedChat puts a conversation on an empty canvas, so a new workspace and a
// new tab both open on the chat, and a cleared canvas recovers one.
func (s *Server) seedChat(canvas string) {
	blocks := records.OnCanvas(s.canvasBlocks(), canvas)
	if len(blocks) > 0 {
		return
	}
	ops := []records.Op{{Type: records.BlockType, After: s.app.Chat.BlockFields(map[string]any{
		"component": records.ComponentName, "props": map[string]any{}, "position": 0, "span": 12, "canvas": canvas, "actor": "system", "created_by": "system",
	})}}
	if canvas == "" {
		ops = append(ops, records.Op{Type: records.BlockType, After: s.app.Chat.BlockFields(map[string]any{
			"component": "search", "props": map[string]any{}, "position": 0, "span": 4, "region": "header", "frame": "bare", "canvas": canvas, "actor": "system", "created_by": "system",
		})})
	}
	records.ApplyOps(s.app.Store, ops...)
}

// homeEntryBlocks returns the link-component blocks on Home that point to a
// specific canvas. A home-entry block has component="link" in its own fields;
// the props map holds href and label only.
func (s *Server) homeEntryBlocks() []*store.Record {
	blocks := records.OnCanvas(s.canvasBlocks(), "")
	var out []*store.Record
	for _, b := range blocks {
		if b.Fields["component"] == "link" {
			out = append(out, b)
		}
	}
	return out
}

// seedHomeEntry adds a home-entry block on Home for one canvas so it shows
// up in the list on /. It does nothing when the entry already exists.
func (s *Server) seedHomeEntry(canvasID string, name string) {
	if canvasID == "" || name == "" {
		return
	}
	for _, b := range s.homeEntryBlocks() {
		props, _ := b.Fields["props"].(map[string]any)
		if props != nil && props["href"] == "/c/"+canvasID {
			return // already has a home-entry for this canvas
		}
	}
	ops := []records.Op{{Type: records.BlockType, After: s.app.Chat.BlockFields(map[string]any{
		"component":  "link",
		"props":      map[string]any{"href": "/c/" + canvasID, "label": name},
		"canvas":     "", // Home
		"position":   0,
		"span":       12,
		"actor":      "system",
		"created_by": "system",
	})}}
	records.ApplyOps(s.app.Store, ops...)
}

// seedHomeEntries creates home-entry blocks on Home for any canvas that does
// not yet have one (retroactive seeding). Called when loading the Home page.
func (s *Server) seedHomeEntries() {
	for _, c := range s.app.Chat.Canvases() {
		if c.ID == "" || c.Name == "" {
			continue // skip Home itself and nameless canvases
		}
		exists := false
		for _, b := range s.homeEntryBlocks() {
			props, _ := b.Fields["props"].(map[string]any)
			if props != nil && props["href"] == "/c/"+c.ID {
				exists = true
				break
			}
		}
		if !exists {
			s.seedHomeEntry(c.ID, c.Name)
		}
	}
}

// canvasOf is the tab a block is on.
func canvasOf(fields map[string]any) string {
	on, _ := fields["canvas"].(string)
	return on
}
