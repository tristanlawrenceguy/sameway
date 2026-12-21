package app

import (
	"net/http"
	"os"
	"time"

	"github.com/tristanlawrenceguy/sameway/internal/devices"
	"github.com/tristanlawrenceguy/sameway/internal/llm"
	"github.com/tristanlawrenceguy/sameway/internal/meetfetch"
	"github.com/tristanlawrenceguy/sameway/internal/notify"
	"github.com/tristanlawrenceguy/sameway/internal/workspace"
)

// Options are what an app takes from where it runs rather than from its
// workspace: what a test sets to have an app of its own, which shares
// nothing with another app in the same program. The zero value is the
// real program's: this computer's clock, its folders (SAMEWAY_KNOWN and
// SAMEWAY_KEYS still name others), the internet.
type Options struct {
	// MemoryDB keeps the records in memory: tests, read-only commands.
	MemoryDB bool
	// Clock is the time it is for the person, for everything said and
	// worked out by the day (today, overdue, rings at); nil is this
	// computer's clock. The app says it in the workspace's zone
	// (workspace.Zone), whatever zone it gives. A test fixes it, so
	// "tomorrow" is never said a minute before midnight about a minute
	// after.
	Clock func() time.Time
	// Machine is where this computer keeps what is no one workspace's:
	// the known list, copies, deleted workspaces, pasted keys. Zero is
	// the person's own (workspace.ThisMachine); a test gives a temp one.
	Machine workspace.Machine
	// HTTP sends what the assistant's webhook actions send; nil is a
	// client with a ten second limit. A test points it at its own server.
	HTTP *http.Client
	// Pages reads a page someone saves to Sameway; nil is one that never
	// reaches this computer or its network. A test reads its own server.
	Pages *http.Client
	// Ntfy is where phone topics are made; "" is notify.NtfyServer.
	Ntfy string
	// Ollama is Ollama on this computer: where it listens and how it is
	// started. The zero value is the real one; a test gives its fake's.
	Ollama llm.Ollama
	// LocalModels are the model servers looked for on this computer when
	// the assistant has none; nil is llm.DefaultCandidates, and an empty
	// list looks for none.
	LocalModels []llm.Candidate
	// KeyCheck is where a pasted or saved key is asked about; the zero
	// value is the providers' own addresses.
	KeyCheck llm.KeyCheck
	// Meetings is where Microsoft and Zoom answer for meeting
	// transcripts; the zero value is their own addresses.
	Meetings meetfetch.At
	// After is how the background jobs wait (App.Jobs); nil is
	// time.After. A test gives a runner.Fake's, so nothing sleeps.
	After func(time.Duration) <-chan time.Time
	// Home is how the home's MQTT broker is connected to
	// (App.ConnectDevices); the zero value is the real network. A test
	// gives its own, so nothing needs a broker.
	Home devices.Home
	// Phone says Sameway itself runs on a phone or tablet (the Android
	// app, android/), not on a computer: no other programs to find or
	// start, no model on the device, and the pages say this phone. The
	// command line sets it from what it was built for; a test sets it.
	Phone bool
}

// Load opens the workspace at dir. Pass memoryDB to use an in-memory store
// (tests and read-only commands).
func Load(dir string, memoryDB bool) (*App, error) {
	return Open(dir, Options{MemoryDB: memoryDB})
}

// Options are what the app was opened with, defaults filled in.
func (a *App) Options() Options { return a.opts }

// clock is the app's clock: Options.Clock, else this computer's, in the
// zone the person's days are in, read each time so a change applies at
// once. Everything worked out by the day takes its zone from it.
func (o Options) clock(zone func() *time.Location) func() time.Time {
	now := o.Clock
	if now == nil {
		now = time.Now
	}
	return func() time.Time { return now().In(zone()) }
}

// Now is the time it is for the person (Options.Clock).
func (a *App) Now() time.Time { return a.Records.Now() }

// LLMConfig is the workspace's model settings with what the app adds:
// the workspace and program a command provider's MCP points at, the keys
// file, and where a key is asked about.
func (a *App) LLMConfig() llm.Config {
	cfg := a.Workspace.Config.LLM
	cfg.Workspace = a.Workspace.Dir
	cfg.Executable, _ = os.Executable()
	cfg.Keys = llm.Keys(a.Workspace.Machine.Keys)
	cfg.KeyCheck = a.opts.KeyCheck
	return cfg
}

// filled is the options with what was left out put in: the real ntfy,
// and the model servers looked for, which on a phone are none.
func (o Options) filled() Options {
	if o.Ntfy == "" {
		o.Ntfy = notify.NtfyServer
	}
	if o.LocalModels == nil && o.Phone {
		o.LocalModels = []llm.Candidate{} // a phone runs no model server to look for
	}
	if o.LocalModels == nil {
		o.LocalModels = llm.DefaultCandidates
	}
	return o
}
