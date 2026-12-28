// Package server is the HTTP layer: HTML pages for people, JSON for agents,
// both generated from the same schema and components.
package server

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/render"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/server/agenda"
	"github.com/tristanlawrenceguy/sameway/internal/server/api"
	"github.com/tristanlawrenceguy/sameway/internal/server/channels"
	"github.com/tristanlawrenceguy/sameway/internal/server/connect"
	"github.com/tristanlawrenceguy/sameway/internal/server/exchange"
	"github.com/tristanlawrenceguy/sameway/internal/server/inbox"
	"github.com/tristanlawrenceguy/sameway/internal/server/media"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/trim"
)

// Server serves one workspace.
type Server struct {
	// routesMux is the route table without the not-found answer around it.
	routesMux *http.ServeMux
	app       *app.App
	css, js   asset // the stylesheet and the page script; assets.go
	mux       *http.ServeMux
	turns     turns
	fleet     *Fleet
	notify    func(title, text, url string) // tells a ring beyond the page; ring.go
	changes   atomic.Int64                  // changes arrived from other computers; see sync.go
	present   presence                      // who else is here just now; see presence.go
	media     *media.Service                // files, recordings and meetings; internal/server/media
	exchange  *exchange.Service             // imports and exports; internal/server/exchange
	connect   *connect.Service              // connecting the assistant to a model; internal/server/connect
	channels  *channels.Service             // Telegram, phone calls and text messages; internal/server/channels
	inbox     *inbox.Service                // email in and what waits to be sorted; internal/server/inbox
	api       *api.Service                  // the JSON API for agents; internal/server/api
	agenda    *agenda.Service               // Today, the brief and the weekly review; internal/server/agenda
	pairing   pairing                       // the codes a phone on the Wi-Fi pairs with; phone_pair.go
	home      homeWatch                     // the owner's phones seen on the home Wi-Fi; home_wifi.go
	computer  []string                      // the folders a search also looks in here; on_computer.go
	hubs      hubsFound                     // the home's hubs found on the Wi-Fi; home_devices.go
}

// New builds the handler for an app.
func New(a *app.App) *Server {
	s := &Server{app: a, css: newAsset("text/css; charset=utf-8", a.Registry.CSS()), js: newAsset("text/javascript; charset=utf-8", a.Registry.JS()), mux: http.NewServeMux()}
	s.media = media.New(face{s})
	s.exchange = exchange.New(face{s})
	s.connect = connect.New(face{s})
	s.channels = channels.New(face{s})
	s.inbox = inbox.New(face{s})
	s.api = api.New(face{s})
	s.agenda = agenda.New(face{s})
	s.routes()
	s.hooks()           // what the rest of the app asks of the pages; see hooks.go
	s.routesMux = s.mux // the routes themselves, for PageRoute (api.go)
	s.mux = s.wrapNotFound(s.mux)
	return s
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// No other site shows a page of this one inside its own, where a
	// press meant for theirs could land on Make it or Delete here; the
	// ask box made for the owner's website is the one that goes there.
	if r.URL.Path != questionPath || !r.URL.Query().Has("embed") {
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
		w.Header().Set("X-Frame-Options", "DENY")
	}
	if r, ok := s.keyed(w, r); ok && s.allowed(w, r) && !s.tried(w, r) { // agent_keys.go, dry_run.go
		s.fresh()
		s.serve(w, r) // a page's actions are an agent's too; see agents.go
	}
}

// page renders a body inside the site layout with the shared navigation.
func (s *Server) page(w http.ResponseWriter, r *http.Request, title string, body template.HTML, opts pageOptions) {
	p := render.Page{
		Site:       s.app.Workspace.Config.Name,
		Title:      title,
		Said:       opts.Said,
		Controls:   s.controlsFor(r),
		Pace:       s.app.Workspace.Config.UI.Pace,
		Hours24:    s.h24(),
		Now:        s.now(),
		ZoneAsk:    records.VisitorOf(r.Context()).Owner() && s.app.Workspace.Config.UI.Zone == "",
		Lang:       s.app.Workspace.Config.UI.Language,
		Text:       s.app.Workspace.Config.UI.Text,
		Spacing:    s.app.Workspace.Config.UI.Spacing,
		Body:       s.here(r, body), // workspaces_phone.go: on a phone, the program's own pages say this phone
		JSONURL:    opts.JSONURL,
		Focus:      opts.Focus,
		FocusLabel: opts.FocusLabel,
		QuietTitle: opts.QuietTitle,
		Kicker:     opts.Kicker,
		Lede:       opts.Lede,
		Dot:        opts.Dot,
		Shell:      opts.Shell,
		Left:       opts.Left, Right: opts.Right,
		Header: opts.Header, Footer: opts.Footer,
		Present:      s.presentFor(r),
		ExtraScripts: opts.ExtraScripts,
		Outcome:      s.told(w, r) + s.sinceNotice(r) + s.updateNotice(r), // restart.go
		EditControls: s.editControls(body, opts.Left, opts.Right, opts.Header, opts.Footer),
	}
	for _, t := range s.app.Types.Types {
		// Entries are listed on their habit's page, not as a list of their own.
		if t.Internal || t.Name == EntryType || !s.listedFor(r, t) {
			continue
		}
		p.Nav = append(p.Nav, s.navList(r, t)) // nav_nest.go
	}
	more := []struct{ href, label string }{{"/search", "Search"}, {"/chat", "Chat"}, {"/activity", "Activity"}, {"/workspaces", "Workspaces"}, {"/help", "Help"}}
	if s.agenda.TodayListed() { // agenda/today.go: the day's page, first, as it is the one opened most
		more = append([]struct{ href, label string }{{"/today", "Today"}}, more...)
	}
	if s.app.Workspace.Config.UI.Developer == "shown" {
		more = append(more, struct{ href, label string }{"/design", "Design system"})
	}
	// The internet reaches none of them. A page it is sent whole, such as
	// the booking link, would otherwise carry six links that each say not
	// found, hidden by the stylesheet but there for an agent or a reader
	// without styles (public_clean.go takes them out of the rest).
	if isPublic(r) {
		more = nil
	}
	for _, l := range more {
		href := l.href
		if href == "/search" {
			href = s.searchFrom(r) // from a kind's pages, a search of that kind
		}
		p.More = append(p.More, s.navLink(href, l.label, r.URL.Path == l.href))
	}
	p.Developer = s.app.Workspace.Config.UI.Developer == "shown"
	out, err := render.RenderPage(p)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if opts.Status != 0 {
		w.WriteHeader(opts.Status)
	}
	w.Write(out)
}

// notFoundPage is a 404 in the same accessible layout as every other page.
func (s *Server) notFoundPage(w http.ResponseWriter, r *http.Request) {
	body := template.HTML(`<p>The page you are looking for does not exist.</p>
` + s.navLink("/", "Home", false))
	s.page(w, r, "404 · Page not found", body, pageOptions{Status: http.StatusNotFound})
}

// detailPageExtraScripts are additional <script> tags rendered in the head on
// content-type record detail pages, enabling inline editing via 09-edit.js.
var detailPageExtraScripts = []template.HTML{
	`<script defer src="/design/base/09-edit.js"></script>`,
}

func (s *Server) navLink(href, label string, current bool) template.HTML {
	h, err := s.app.Registry.Render("link", map[string]any{"href": href, "label": label, "current": current})
	if err != nil {
		return template.HTML(template.HTMLEscapeString(label))
	}
	return h
}

// component renders a component or, if that fails, a visible error so a
// broken block never silently disappears. The person reads what could not
// be shown and what to do in plain words; why, in the schema's terms, goes
// to the log.
func (s *Server) component(name string, props map[string]any) template.HTML {
	h, err := s.app.Registry.Render(name, props)
	if err != nil {
		log.Printf("render %s: %v", name, err)
		msg := fmt.Sprintf("This %s could not be shown. Something it was given is missing or not right; ask the assistant to fix it.", strings.ReplaceAll(name, "-", " "))
		h, err = s.app.Registry.Render("alert", map[string]any{"kind": "danger", "message": msg})
		if err != nil {
			return template.HTML("<p>" + template.HTMLEscapeString(msg) + "</p>")
		}
	}
	return h
}

// fail reports an unexpected error as a page.
func (s *Server) fail(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	status := http.StatusInternalServerError
	if errors.Is(err, store.ErrNotFound) {
		status = http.StatusNotFound
	}
	http.Error(w, err.Error(), status)
}

// listed says whether a list belongs in the sidebar: one with something in
// it, or one the person made themselves, which they will want to see even
// before its first record. An empty list the system provides, such as
// files in a workspace with no files, is not in the way, nor an empty
// one an agent made. ui.lists: all
// shows every one.
func (s *Server) listed(t *schema.Type) bool {
	if t.Hidden {
		return false
	}
	if s.app.Workspace.Config.UI.Lists == "all" {
		return true
	}
	n, err := s.app.Store.Count(t.Name)
	if err != nil || n > 0 {
		return true
	}
	// Empty: one Sameway provides waits for its first record, and so does
	// one an agent made, often to try something (test_adhoc, test_agent),
	// which sat in every person's navigation (crew finding 0746). What the
	// person or the assistant made is theirs, listed from the start.
	return !t.Provided && !s.app.Chat.MadeByAgent(t.Name)
}

// linkTitle is the name of the record at /t/<type>/<id>, or nothing.
func (s *Server) linkTitle(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/t/"), "/")
	if len(parts) != 2 {
		return ""
	}
	t, ok := s.app.Types.Get(parts[0])
	if !ok {
		return ""
	}
	rec, err := s.app.Store.Get(t.Name, parts[1])
	if err != nil {
		return ""
	}
	return trim.Title(s.title(t, rec))
}
