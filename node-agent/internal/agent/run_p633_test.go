package agent_test

import (
	"net"
	"path/filepath"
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
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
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
	t.Setenv("SHIELD_GOST_API_COUNT_FILE", apiCountPath)

	done := make(chan int, 1)
	start := time.Now()
	go func() {
		done <- agent.Run(agent.Options{
			Config: nodeconfig.File{
				ControlURL: controlURL,
				NodeID:     "00000000-0000-4000-8000-000000000001",
				SecretFile: secretPath,
			},
			GostBin: fakeGost,
			WorkDir: dir,
		})
	}()

	select {
	case code := <-done:
		elapsed := time.Since(start)
		if elapsed >= 9*time.Second {
			t.Fatalf("agent ended after %v, want first attempt under 9s", elapsed)
		}
		if got := readCountFile(t, apiCountPath); got != 0 {
			t.Fatalf("gost API count: %d want 0", got)
		}
		if code != 1 {
			t.Fatalf("exit code: %d want 1 on hang timeout", code)
		}
	case <-time.After(9 * time.Second):
		t.Fatal("agent did not finish heartbeat attempt within 9s")
	}
}
