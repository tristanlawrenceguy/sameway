// Package resolve has names looked up at the DNS servers it is given,
// for a system that does not say where its own are in the file Go reads
// (/etc/resolv.conf). Android is one: without this a copy of Sameway
// built for a phone asks 127.0.0.1 for every name and reaches no model,
// mail service or calendar.
package resolve

import (
	"context"
	"errors"
	"net"
	"strings"
)

// Fallback is asked when no server is given: public resolvers, so a
// phone whose app could not say which the network uses still resolves.
var Fallback = []string{"1.1.1.1", "8.8.8.8"}

// Servers reads a list such as "192.168.1.1, 2001:db8::1" into the
// addresses in it, leaving out what is not an address.
func Servers(list string) []string {
	var out []string
	for _, s := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		if net.ParseIP(s) != nil {
			out = append(out, s)
		}
	}
	return out
}

// Resolver looks names up at servers, in order, moving to the next when
// one cannot be reached; with none it asks Fallback.
func Resolver(servers []string) *net.Resolver {
	return at(servers, "53")
}

// at is Resolver with the port the servers answer on, which a test moves.
func at(servers []string, port string) *net.Resolver {
	if len(servers) == 0 {
		servers = Fallback
	}
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		var errs []error
		for _, s := range servers {
			conn, err := d.DialContext(ctx, network, net.JoinHostPort(s, port))
			if err == nil {
				return conn, nil
			}
			errs = append(errs, err)
		}
		return nil, errors.Join(errs...)
	}}
}
