//go:build notailscale

package tailnet

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// Start, in a copy of Sameway built without Tailscale (go build -tags
// notailscale, a smaller program that builds sooner): nothing to do with
// no name set, and with one, why this copy cannot join and what can.
func Start(_ context.Context, cfg Config, _ http.Handler, _ Admit, _ *Funnel, _ func(Status)) error {
	if strings.TrimSpace(cfg.Name) == "" {
		return nil
	}
	return errors.New("this copy of Sameway was built without Tailscale, so it cannot open on your other devices that way; a release from github.com/tristanlawrenceguy/sameway/releases can, or one built without the notailscale tag")
}
