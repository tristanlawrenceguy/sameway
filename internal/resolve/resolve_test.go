package resolve

import (
	"context"
	"net"
	"slices"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

func TestServersKeepsOnlyAddresses(t *testing.T) {
	t.Parallel()
	got := Servers("192.168.1.1, 2001:db8::1;not-an-address  10.0.0.1")
	if want := []string{"192.168.1.1", "2001:db8::1", "10.0.0.1"}; !slices.Equal(got, want) {
		t.Errorf("Servers = %v, want %v", got, want)
	}
	if got := Servers(""); len(got) != 0 {
		t.Errorf("nothing given should be no servers, got %v", got)
	}
}

// A name is looked up at the server given, not at this computer's own:
// a small DNS server on a port of its own answers one name.
func TestNamesAreLookedUpAtTheServersGiven(t *testing.T) {
	t.Parallel()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Skip("no UDP on this computer:", err)
	}
	defer pc.Close()
	go answer(pc)
	_, port, _ := net.SplitHostPort(pc.LocalAddr().String())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	addrs, err := at([]string{"127.0.0.1"}, port).LookupHost(ctx, "model.example.")
	if err != nil || !slices.Contains(addrs, "192.0.2.7") {
		t.Errorf("LookupHost = %v, %v; want 192.0.2.7 from the server given", addrs, err)
	}
}

// answer says every A question is 192.0.2.7, and that there is no AAAA.
func answer(pc net.PacketConn) {
	buf := make([]byte, 1500)
	for {
		n, from, err := pc.ReadFrom(buf)
		if err != nil {
			return
		}
		var p dnsmessage.Parser
		h, err := p.Start(buf[:n])
		if err != nil {
			continue
		}
		q, err := p.Question()
		if err != nil {
			continue
		}
		msg := dnsmessage.Message{Header: dnsmessage.Header{ID: h.ID, Response: true, RecursionAvailable: true}, Questions: []dnsmessage.Question{q}}
		if q.Type == dnsmessage.TypeA {
			msg.Answers = []dnsmessage.Resource{{
				Header: dnsmessage.ResourceHeader{Name: q.Name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET, TTL: 60},
				Body:   &dnsmessage.AResource{A: [4]byte{192, 0, 2, 7}},
			}}
		}
		out, err := msg.Pack()
		if err == nil {
			pc.WriteTo(out, from)
		}
	}
}
