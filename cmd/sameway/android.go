//go:build android

package main

import (
	"net"
	"os"

	"github.com/tristanlawrenceguy/sameway/internal/resolve"
)

// On a phone, Android does not keep its DNS servers where Go looks, so
// the app that starts this program (android/) passes the network's in
// SAMEWAY_DNS, and names are looked up there. Everything else the app
// passes is what Go already reads: HOME, TMPDIR, TZ and SSL_CERT_DIR.
func init() {
	net.DefaultResolver = resolve.Resolver(resolve.Servers(os.Getenv("SAMEWAY_DNS")))
}
