package server

import (
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
)

type remoteAddrConn struct {
	net.Conn
	addr net.Addr
}

func (c *remoteAddrConn) RemoteAddr() net.Addr {
	return c.addr
}

func TestPeerLogMappedIPv4(t *testing.T) {
	testPeerLog(t, &net.TCPAddr{
		IP:   net.ParseIP("::ffff:203.0.113.10"),
		Port: 40000,
	}, "peer 203.0.113.10 ping\n")
}

func TestPeerLogIPv6(t *testing.T) {
	testPeerLog(t, &net.TCPAddr{
		IP:   net.ParseIP("2001:0DB8::1"),
		Port: 40001,
	}, "peer 2001:db8::1 ping\n")
}

func testPeerLog(t *testing.T, remote net.Addr, wantLog string) {
	srv, cli := net.Pipe()
	defer srv.Close()
	defer cli.Close()

	logBuf := &bytes.Buffer{}
	conn := &remoteAddrConn{Conn: srv, addr: remote}
	go handleConn(conn, logBuf)

	if _, err := io.WriteString(cli, "ping\n"); err != nil {
		t.Fatal(err)
	}

	resp := make([]byte, 5)
	if _, err := io.ReadFull(cli, resp); err != nil {
		t.Fatal(err)
	}
	if string(resp) != "pong\n" {
		t.Fatalf("response %q", resp)
	}

	got := logBuf.String()
	if got != wantLog {
		t.Fatalf("log %q want %q", got, wantLog)
	}
	if strings.ContainsAny(got, "[]") {
		t.Fatalf("log contains brackets: %q", got)
	}
}
