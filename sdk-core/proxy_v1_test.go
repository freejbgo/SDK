package sdkcore

import (
	"encoding/binary"
	"net"
	"testing"
)

func TestParseProxyV1TCP4SourceP903(t *testing.T) {
	line := "PROXY TCP4 203.0.113.8 10.0.0.1 54321 80"
	ip, ok := parseProxyV1TCP4Source(line)
	if !ok {
		t.Fatal("expected ok")
	}
	want := binary.BigEndian.Uint32(net.ParseIP("203.0.113.8").To4())
	if ip != want {
		t.Fatalf("ip=%#x want %#x", ip, want)
	}
}

func TestParseProxyV1TCP6SourceP913(t *testing.T) {
	line := "PROXY TCP6 2001:db8::8 2001:db8::9 54321 80"
	addr, ok := parseProxyV1ClientAddr(line)
	if !ok {
		t.Fatal("expected ok")
	}
	want := net.ParseIP("2001:db8::8")
	if !addr.Is6() || addr.String() != want.String() {
		t.Fatalf("addr=%s want %s", addr, want)
	}
	if _, ok := parseProxyV1TCP4Source(line); ok {
		t.Fatal("TCP4 helper should not accept TCP6 line")
	}
}

func TestParseProxyV1RejectsBadLinesP903(t *testing.T) {
	cases := []string{
		"PROXY UNKNOWN\r\n",
		"GET / HTTP/1.1\r\n",
		"PROXY TCP4 999.999.999.999 10.0.0.1 1 2",
		"PROXY TCP6 203.0.113.10 10.0.0.1 1 2",
	}
	for _, line := range cases {
		if _, ok := parseProxyV1ClientAddr(line); ok {
			t.Fatalf("expected reject for %q", line)
		}
	}
}
