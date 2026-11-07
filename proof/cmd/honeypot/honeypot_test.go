package main_test

import (
	"bytes"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"shield/proof/cmd/honeypot/server"
	"shield/testwait"
)

// syncLog wraps bytes.Buffer for concurrent server writes and test reads under -race.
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

func TestHoneypotRecordsPeerWithoutReply(t *testing.T) {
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

	wantLog := "peer 127.0.0.1 accepted\n"
	testwait.PollUntil(t, 2*time.Second, "honeypot peer log", func() bool {
		return logBuf.String() == wantLog
	})

	if _, err := io.WriteString(conn, "ping\n"); err != nil {
		t.Fatal(err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	buf := make([]byte, 16)
	n, err := conn.Read(buf)
	if n != 0 {
		t.Fatalf("read %d bytes: %q", n, buf[:n])
	}
	if err == nil {
		t.Fatal("expected read timeout or EOF without data")
	}
}
