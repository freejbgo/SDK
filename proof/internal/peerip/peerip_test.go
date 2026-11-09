package peerip

import (
	"net"
	"testing"
)

func TestFromAddrMappedIPv4(t *testing.T) {
	got := FromAddr(&net.TCPAddr{IP: net.ParseIP("::ffff:203.0.113.10"), Port: 1})
	if got != "203.0.113.10" {
		t.Fatalf("got %q", got)
	}
}

func TestFromAddrNil(t *testing.T) {
	if got := FromAddr(nil); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestFromAddrIPv6(t *testing.T) {
	got := FromAddr(&net.TCPAddr{IP: net.ParseIP("2001:0DB8::1"), Port: 1})
	if got != "2001:db8::1" {
		t.Fatalf("got %q", got)
	}
}
