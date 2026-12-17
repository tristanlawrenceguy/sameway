// Package chat runs the conversation between a person and a model that can
// edit the canvas through tools. It is used by the web page and by the CLI.
package chat

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/automate"
	"github.com/tristanlawrenceguy/sameway/internal/blocks"
	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/records"
	"github.com/tristanlawrenceguy/sameway/internal/render"
	"github.com/tristanlawrenceguy/sameway/internal/schema"
	"github.com/tristanlawrenceguy/sameway/internal/store"
	"github.com/tristanlawrenceguy/sameway/internal/trim"
	"github.com/tristanlawrenceguy/sameway/internal/update"
)

// Service holds the dependencies for one workspace's chat.
type Service struct {
	// Book is the workspace's records: the store, the settings, the log
	// and undoing it. See internal/records.
	*records.Book
	// Update looks for a new version of the sameway program and installs
	// it when told to, set by the app; nil when this build cannot update
	// itself. See internal/update.
	Update func(ctx context.Context, install bool) (update.Outcome, error)
	// AddField and AddType change the workspace's schema while it runs, set
	// by the app; nil when the workspace cannot be changed from here.
	AddField     func(typeName string, f schema.Field) (*schema.Type, error)
	Reshape      Reshaper // changes a type after it is made; see reshape.go
	AddType      func(t *schema.Type) (*schema.Type, error)
	Registry     *render.Registry
	Provider     llm.Provider
	ProviderErr  error
	HistoryLimit int
	// Workdir is where kept files are read from: the workspace, set by
	// the app.
	Workdir string
	// Ollama is Ollama on this computer, set by the app: a model there is
	// readied ahead (warm.go) and given fewer tools (toolset.go).
	Ollama llm.Ollama
	// Look reads a page of the workspace the way the person gets it, with
	// its scripts run where a browser is at hand; set by the server, nil
	// where there is none. See look.go.
	Look func(ctx context.Context, ask map[string]any) (string, error)
	// Blocks is what a block is worked out from, to check one the way its
	// page will resolve it before it is written (check.go); nil where
	// there are no records, and a block is then held to its props schema
	// only.
	Blocks *blocks.Workspace
	// Automate runs the person's actions, set by the app. See
	// internal/automate.
	Automate *automate.Service
	// Picture is a picture file's bytes, ready for a model to see, set by
	// the server; see pictures.go.
	Picture func(fileID string) (llm.Image, bool)
	// Home is the machine's side of the assistant's tools, set by the
	// server; see home_tools.go.
	Home Home
	// Tailnet waits up to the given time for the next step of joining the
	// person's Tailscale network and says it in their words; nil where the
	// workspace is not being served. See settings.go.
	Tailnet func(wait time.Duration) string
	// Reach is the client that reaches other machines on the person's
	// Tailscale network, as this workspace: how it asks someone else's
	// Sameway (ask_someone.go). nil, or answering nil, where it is not on one.
	Reach func() *http.Client
	// KeepLink asks for the file at a web address and keeps it, answering
	// its name once the site has said what it is; set by the server
	// (media/link.go), nil when there is none.
	KeepLink func(link string) (name string, err error)
	// Published says which content types the internet may read just now,
	// set by the server: what the assistant reaches for a visitor from the
	// internet (reach.go). nil is none.
	Published func() map[string]bool
	// Requested tells the owner a request from someone waits for them,
	// set by the server; nil tells no one. See requests_made.go.
	Requested func(summary string)
	// MailFrom is the address of the owner's connected mailbox that
	// Sameway reads, "" for none, and Mail sends one email from it, asking
	// for answers there, and gives its Message-ID; both set by the server.
	// See send_email.go and email_conversation.go.
	MailFrom func() string
	Mail     func(Outgoing) (string, error)
	// Channel says something to someone who asked on a channel of the
	// server's, such as Telegram, and whether they were reached there;
	// nil reaches nobody. See channel.go.
	Channel func(v records.Visitor, text string) bool
	// StripeKey is the owner's Stripe key, "" for none; set by the server.
	// See payments.go.
	StripeKey func() string
	// Phones says whether Twilio is connected, and Phone rings a number to
	// ask one question; both set by the server. See phone_ask.go.
	Phones func() bool
	Phone  func(number, who, question string) error
	// Doors says each way in the server keeps and whether it is open, one
	// line each, for ways_in; set by the server.
	Doors func() []string
	// Address is this Sameway's address on the internet, once something
	// is published and Funnel is up, or ""; set by the command line.
	Address func() string
	// Needs is what the person has said they need, and Language the
	// workspace's language; both go into every prompt. Set by the app.
	Needs, Language string
	// Measured is each block as the person's own browser drew it, for
	// Layout now; nil where nothing is measured. See measured.go.
	Measured *Measures
	// convo is the chat that is open, once known; see Current.
	convo       string
	ExtraPrompt string

	// who is the one this service speaks for, when it is not the owner;
	// see people.go.
	who records.Visitor
	// inAnswer is set while a yes runs what it carries, which may answer
	// another question without waiting on the one being answered; see
	// propose.go.
	inAnswer bool
	// agent is the program outside Sameway this service runs tools for,
	// nil for the assistant in the app; see agent.go.
	agent *records.Agent

	// current is the tab the person is looking at while a turn runs: "" is
	// Home. New blocks land there, and the prompt describes that tab.
	current string
	// told is the tab a tool process was told of (Looking, people.go).
	told string
}

// Available reports whether the workspace has the content types the chat
// needs. The error explains what is missing.
func (s *Service) Available() error {
	for _, name := range []string{records.MessageType, records.BlockType} {
		if _, ok := s.Store.Types().Get(name); !ok {
			return fmt.Errorf("content type %q is missing from schema/; run `sameway init --force` to restore it", name)
		}
	}
	return nil
}

// Send is SendOn for a person looking at Home.
func (s *Service) Send(ctx context.Context, text string) (*store.Record, error) {
	return s.SendOn(ctx, "", text)
}

// SendOn records the person's message, runs the model with tools until it
// produces a final answer, records that answer with the list of canvas
// changes it made, and returns it. canvas is the tab the person is looking
// at, "" for Home: new blocks go there and the prompt describes it.
// Failures are recorded as an error message in the conversation and also
// returned.
func (s *Service) SendOn(ctx context.Context, canvas, text string) (*store.Record, error) {
	return s.SendFile(ctx, canvas, text, "")
}

// SendFile is SendOn with a file attached: the message carries the file's
// id, the model gets the file's text with the message, and the person
// sees which file went with what they said.
func (s *Service) sendTurn(ctx context.Context, canvas, text, fileID string, on func(Event)) (*store.Record, error) {
	if err := s.Available(); err != nil {
		return nil, err
	}
	if !s.HasCanvas(canvas) {
		return nil, fmt.Errorf("there is no canvas %q", canvas)
	}
	s.current = canvas
	text = strings.TrimSpace(text)
	if text == "" && fileID != "" {
		text = "Here is a file."
	}
	if text == "" {
		return nil, errors.New("message is empty")
	}
	fields := map[string]any{"role": "user", "content": text}
	if fileID != "" {
		fields["file"] = fileID
	}
	mine, err := s.message(fields)
	if err != nil {
		return nil, err
	}
	if on != nil {
		on(Event{Kind: "said", ID: mine.ID})
	}
	actor, by := "human", records.VisitorOf(ctx).Who()
	if name := automate.By(ctx); name != "" {
		actor, by = "system", name // asked by an automation, not the person; automate/happened.go
	}
	said := records.Record(s.Store, actor, records.Change{Action: "said", Detail: records.SaidWords(text, 80), Via: records.Via(ctx), By: by})
	if s.Provider == nil {
		err := s.ProviderErr
		if err == nil {
			err = llm.ErrNotConfigured
		}
		return s.fail(err)
	}
	history, err := s.history()
	if err != nil {
		return nil, err
	}
	req := llm.Request{System: s.systemPrompt(history), Messages: history, Tools: s.toolsFor(s.Tools(), history), For: s.forWhom(), On: s.current} // toolset.go, reach.go
	if on != nil && s.runsToolsOutside() {
		// The tools run in another program; the log is where their
		// changes show, so it is watched while the turn runs.
		defer s.watch(ctx, said, on)()
	}
	var changes []records.Change
	var tools []map[string]any
	end := endings{asked: text}
	var p progress
	for {
		resp, err := s.complete(ctx, req, on)
		if err != nil {
			return s.broke(ctx, err, said, changes, tools, end) // ending.go
		}
		if len(resp.ToolCalls) == 0 {
			reply, again := s.ending(ctx, strings.TrimSpace(resp.Text), said, changes, tools, &end, on) // ending.go
			if again != nil {
				req.Messages = append(req.Messages, again...)
				continue
			}
			return s.reply(said, reply, changes, tools)
		}
		if why := p.check(resp.ToolCalls); why != "" {
			return s.wrapUp(ctx, req, why, said, changes, tools, on)
		}
		req.Messages = append(req.Messages, llm.Message{Role: llm.RoleAssistant, Content: resp.Text, ToolCalls: resp.ToolCalls})
		results := llm.Message{Role: llm.RoleTool}
		for _, call := range resp.ToolCalls {
			if on != nil {
				label, aim := s.doing(call)
				on(Event{Kind: "tool", Tool: call.Name, Label: label, Aim: aim})
			}
			r := s.run(call)
			results.ToolResults = append(results.ToolResults, llm.ToolResult{CallID: call.ID, Content: r.text, IsError: r.isErr})
			tools = append(tools, used(call, r))
			if r.change != nil {
				changes = append(changes, *r.change)
			}
			changes = append(changes, r.changes...)
			if on != nil {
				if r.change != nil {
					on(Event{Kind: "change", Change: r.change})
				}
				for i := range r.changes {
					on(Event{Kind: "change", Change: &r.changes[i]})
				}
			}
		}
		req.Messages = append(req.Messages, results)
		s.refresh(&req) // toolset.go: the canvas changed, and more_tools may have brought a tool
		if why := p.round(results.ToolResults); why != "" {
			return s.wrapUp(ctx, req, why, said, changes, tools, on)
		}
	}
}

// fields drops keys the workspace's schema does not define, so a record
// written by newer code still saves into an older workspace. Internal
// types are completed from the built-in preset when the app loads
// (schema.Set.Complete), so a layout field the tools offer is never lost
// this way; what remains is a safety net for a field a workspace has
// deliberately removed.
func (s *Service) fields(typeName string, in map[string]any) map[string]any {
	t, ok := s.Store.Types().Get(typeName)
	if !ok {
		return in
	}
	out := map[string]any{}
	for k, v := range in {
		if _, known := t.Field(k); known {
			out[k] = v
		}
	}
	return out
}

// fail stores an error notice in the conversation and returns it with the error.
func (s *Service) fail(err error) (*store.Record, error) {
	// The conversation keeps the trouble in a person's words; what the
	// program said is in the server's log.
	log.Printf("chat: %v", err)
	records.Record(s.Store, "system", records.Change{Action: "failed", Detail: trim.Line(SanitizeError(err.Error()), 200)})
	rec, storeErr := s.message(map[string]any{"role": "error", "content": SanitizeError(err.Error())})
	if storeErr != nil {
		return nil, storeErr
	}
	return rec, err
}
