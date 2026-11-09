package main_test

import (
	"bytes"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"shield/proof/cmd/origin/server"
	"shield/testwait"
)

type syncLog struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncLog) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncLog) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func TestOriginPingPong(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	logBuf := &syncLog{}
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

	want := "peer 127.0.0.1 ping\n"
	testwait.PollUntil(t, 2*time.Second, "origin peer log", func() bool {
		return logBuf.String() == want
	})
}
