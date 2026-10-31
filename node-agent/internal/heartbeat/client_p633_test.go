package heartbeat_test

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/nodesecret"
)

func TestPostTimesOutWithin9SecondsWhenStubHangsP633(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	release := make(chan struct{})
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		<-release
	}()

	url := "http://" + ln.Addr().String() + "/v1/node/heartbeat"
	body, err := heartbeat.FirstBody()
	if err != nil {
		t.Fatalf("body: %v", err)
	}

	start := time.Now()
	_, _, err = heartbeat.Post(context.Background(), url, nodesecret.ValidTestSecret(), body)
	elapsed := time.Since(start)
	close(release)

	if err == nil {
		t.Fatal("expected timeout error")
	}
	if elapsed >= 9*time.Second {
		t.Fatalf("heartbeat attempt took %v, want under 9s", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) && !isClientTimeout(err) {
		t.Fatalf("error: %v", err)
	}
}

func isClientTimeout(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "Timeout") ||
		strings.Contains(msg, "deadline exceeded")
}

func TestPostTimeoutConstantP633(t *testing.T) {
	if got := heartbeat.PostTimeoutForTest(); got != 8*time.Second {
		t.Fatalf("post timeout: %v want 8s", got)
	}
}
