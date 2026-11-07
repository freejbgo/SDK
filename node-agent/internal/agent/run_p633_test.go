package agent_test

import (
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunHangingHeartbeatNoGostAPIWithin9SecondsP633(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	release := make(chan struct{})
	defer close(release)
	var connects atomic.Uint32
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			connects.Add(1)
			go func(c net.Conn) {
				defer c.Close()
				<-release
			}(conn)
		}
	}()

	controlURL := "http://" + ln.Addr().String()

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	apiCountPath := filepath.Join(dir, "api.count")

	listenPort := freePort(t)
	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(listenPort))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	configureFakeGostAPI(t)
	t.Setenv("SHIELD_GOST_API_COUNT_FILE", apiCountPath)

	done := make(chan int, 1)
	start := time.Now()
	stop := make(chan struct{})
	go func() {
		done <- agent.Run(agent.Options{
			Config: nodeconfig.File{
				ControlURL: controlURL,
				NodeID:     "00000000-0000-4000-8000-000000000001",
				SecretFile: secretPath,
			},
			GostBin:  fakeGost,
			WorkDir:  dir,
			Shutdown: stop,
		})
	}()

	// Must match heartbeat post timeout (see heartbeat.TestPostTimeoutConstantP633).
	postTimeout := 8 * time.Second
	waitUntil(t, 10*time.Second, "hanging heartbeat connect and post timeout", func() bool {
		return connects.Load() >= 1 && time.Since(start) >= postTimeout
	})
	elapsed := time.Since(start)
	if elapsed >= 9*time.Second {
		t.Fatalf("first heartbeat attempt took %v, want under 9s", elapsed)
	}
	if got := readCountFile(t, apiCountPath); got != 0 {
		t.Fatalf("gost API count: %d want 0", got)
	}
	select {
	case code := <-done:
		t.Fatalf("agent exited early with code %d on hang timeout", code)
	default:
	}

	close(stop)
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("shutdown exit code: %d want 0", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}
}
