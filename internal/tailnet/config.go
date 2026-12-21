// Package tailnet puts the workspace on the person's own Tailscale
// network, so a phone or another computer signed in to the same tailnet
// opens it from anywhere: no port forwarding, nothing public. The node
// runs inside this program (tsnet); nothing else needs installing on the
// machine that serves. Who gets in is decided by the workspace; see Admit.
package tailnet

import (
	"context"
	"net/http"
)

// What the rest of Sameway says to this package, which needs nothing of
// Tailscale's own: the settings, who is let in, and what is published.
// Joining the tailnet is tailnet.go, or off.go in a build made without
// Tailscale (the notailscale tag).

// Config is the tailnet section of workspace.yaml.
type Config struct {
	// Name is the machine name on the tailnet, which becomes the address:
	// name: home is https://home.<tailnet>.ts.net. Empty means off.
	Name string `yaml:"name"`
	// Peers are the other computers hosting this same workspace, by their
	// machine name on the tailnet, comma separated: this copy keeps in
	// step with each. See internal/sync.
	Peers string `yaml:"peers"`
	// AuthKeyEnv names the environment variable holding a Tailscale auth
	// key, for a machine nobody signs in on. Without one, the first start
	// prints a link to sign in once; the node remembers it after that.
	AuthKeyEnv string `yaml:"auth_key_env"`
}

// Funnel is what the workspace publishes to the internet, at its tailnet
// address, through Tailscale Funnel: Want says whether anything is
// published just now, and Handler answers the internet. The listener is
// Funnel's alone (FunnelOnly), so the internet only ever reaches Handler
// and the tailnet only ever reaches the workspace, at the same address.
type Funnel struct {
	Want    func() bool
	Handler http.Handler
}

// Peer is who is at the other end of a request over the tailnet, as
// Tailscale knows them: their login (an email), the name they go by, the
// device, and whether they are the person who signed this node in.
type Peer struct {
	Login  string
	Name   string
	Device string
	Owner  bool
}

// Admit decides whether a peer gets in. It answers the request's context
// marked with who they are, or what to tell them when they do not. Nil
// lets in the owner alone.
type Admit func(ctx context.Context, p Peer) (context.Context, string, bool)
