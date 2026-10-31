package agent_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunRestartsGostWithin9sAfterHangFollowingTwo500P638(t *testing.T) {
	var (
		beats        atomic.Int64
		hangAccepted atomic.Int64
		hangAt       time.Time
	)
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch beats.Add(1) {
		case 1, 2:
			w.WriteHeader(http.StatusInternalServerError)
		case 3:
			hangAt = time.Now()
			hangAccepted.Store(1)
			hj, ok := w.(http.Hijacker)
			if !ok {
				t.Error("server does not support hijack")
				return
			}
			conn, _, err := hj.Hijack()
			if err != nil {
				return
			}
			defer conn.Close()
			select {}
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer stub.Close()

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}

	listenPort := freePort(t)
	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(listenPort))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	configureFakeGostAPI(t)

	cfg := nodeconfig.File{
		ControlURL: stub.URL,
		NodeID:     "00000000-0000-4000-8000-000000000001",
		SecretFile: secretPath,
	}

	var childStarts atomic.Int64
	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config:            cfg,
			GostBin:           fakeGost,
			WorkDir:           dir,
			Shutdown:          stop,
			HeartbeatInterval: 120 * time.Millisecond,
			OnChildStart: func(pid int) {
				childStarts.Add(1)
			},
		})
	}()

	deadline := time.Now().Add(25 * time.Second)
	for {
		if hangAccepted.Load() == 1 && childStarts.Load() >= 2 {
			elapsed := time.Since(hangAt)
			if elapsed >= 9*time.Second {
				t.Fatalf("gost restart %v after hang accept, want under 9s", elapsed)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout: beats=%d hang=%d starts=%d",
				beats.Load(), hangAccepted.Load(), childStarts.Load())
		}
		time.Sleep(50 * time.Millisecond)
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
