// Package channels is the ways in and out through the person's own
// accounts elsewhere: a Telegram bot that is their assistant on their
// phone and a way for anyone to ask them, and a phone number with Twilio
// whose calls and text messages the assistant answers and from which it
// rings a business with one question. Whoever writes or rings is answered
// as a visitor to the published pages is (chat/channel.go). The server
// holds one Service and adds its Routes to the one route table.
package channels

import (
	"net/http"

	"github.com/tristanlawrenceguy/sameway/internal/app"
	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/web"
)

// Deps is what channels needs of the server: what every feature does
// (web.Deps), and where the internet reaches this workspace.
type Deps interface {
	web.Deps
	// InternetAt is where the internet reaches this workspace, or ""
	// when it cannot yet.
	InternetAt(r *http.Request) string
}

// Service is the channels of one workspace.
type Service struct {
	Deps
	app *app.App
}

// New is the channels of the workspace the server serves.
func New(d Deps) *Service { return &Service{Deps: d, app: d.App()} }

// keys is the file a pasted token is kept in (workspace.Machine).
func (s *Service) keys() llm.Keys { return llm.Keys(s.app.Workspace.Machine.Keys) }
