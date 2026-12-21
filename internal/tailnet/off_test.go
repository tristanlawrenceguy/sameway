//go:build notailscale

package tailnet_test

import (
	"context"
	"strings"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/tailnet"
)

// A copy built without Tailscale says so when a name is set, and where
// to get one that can, rather than staying silently off the tailnet.
func TestACopyBuiltWithoutTailscaleSaysSo(t *testing.T) {
	t.Parallel()
	err := tailnet.Start(context.Background(), tailnet.Config{Name: "home"}, nil, nil, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "built without Tailscale") || !strings.Contains(err.Error(), "releases") {
		t.Errorf("Start with a name = %v; want why it cannot join and where a copy that can is", err)
	}
}
