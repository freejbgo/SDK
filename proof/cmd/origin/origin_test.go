package main_test

import (
	"bytes"
	"io"
	"net"
	"testing"

	"shield/proof/cmd/origin/server"
)

func TestOriginPingPong(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	logBuf := &bytes.Buffer{}
	go func() {
		_ = server.Serve(ln, logBuf)
	}()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if _, err := io.WriteString(conn, "ping\n"); err != nil {
		t.Fatal(err)
	}

	resp := make([]byte, 5)
	if _, err := io.ReadFull(conn, resp); err != nil {
		t.Fatal(err)
	}
	if string(resp) != "pong\n" {
		t.Fatalf("response %q", resp)
	}

	logLine := logBuf.String()
	want := "peer 127.0.0.1 ping\n"
	if logLine != want {
		t.Fatalf("log %q want %q", logLine, want)
	}
}
