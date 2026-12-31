package server

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/tristanlawrenceguy/sameway/internal/ui"
)

// On a phone (android/) there is one workspace, kept in the app: no
// folders to choose, no others to start, nothing to open at sign-in, no
// cloud folder and no phone to pair, since this is the phone. The page
// says where the workspace is, takes everything out as a file, and keeps
// who else may come in and the home's devices, which a phone has as a
// computer does.

// showWorkspacesOnPhone is the Workspaces page as a phone has it.
func (s *Server) showWorkspacesOnPhone(w http.ResponseWriter, r *http.Request, problem string) {
	var b strings.Builder
	if problem != "" {
		b.WriteString(string(s.part(ui.Alert{Kind: ui.Warning, Message: problem})))
	}
	b.WriteString(`<section class="sw-stack" aria-labelledby="ws-this"><h2 id="ws-this">This workspace</h2>`)
	b.WriteString(string(s.component("card", map[string]any{"title": s.app.Workspace.Config.Name, "meta": "Kept in the Sameway app on this phone. Removing the app removes it, so take a copy out first.", "level": 3})))
	b.WriteString(s.exchange.TakeEverything(r)) // see export_docs.go
	b.WriteString(`</section>`)
	b.WriteString(s.devicesSection(r)) // home_devices.go
	b.WriteString(s.accessSection(r))  // access_list.go
	s.page(w, r, "Workspaces", template.HTML(b.String()), pageOptions{Lede: "Your workspace, kept on this phone.", JSONURL: "/api/workspaces"})
}

// programPages are the pages that hold the program's own words and
// little of the person's: where to connect a service, what can be
// brought in. On a phone their words are said as they are true there
// (app.Here). A page of the person's records is never reworded: what
// they wrote is theirs, on a row and in the box they edit it in.
var programPages = map[string]bool{
	"/help": true, "/workspaces": true, "/calls": true, "/payments": true, "/telegram": true,
	"/mail": true, "/calendars": true, "/bring": true, "/templates": true,
}

// here is a page's body as it is true where Sameway runs.
func (s *Server) here(r *http.Request, body template.HTML) template.HTML {
	if !s.app.Phone() || !programPages[r.URL.Path] {
		return body
	}
	return template.HTML(s.app.Here(string(body)))
}
