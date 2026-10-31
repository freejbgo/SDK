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

func TestRunRestartsGostAfterTwo500Then302P637(t *testing.T) {
	redirectTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"services":[]}`))
	}))
	defer redirectTarget.Close()

	var beats atomic.Int64
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch beats.Add(1) {
		case 1, 2:
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.Header().Set("Location", redirectTarget.URL)
			w.WriteHeader(http.StatusFound)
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

	cfg := nodeconfig.File{
		ControlURL: stub.URL,
		NodeID:     "00000000-0000-4000-8000-000000000001",
		SecretFile: secretPath,
	}

	var (
		childStarts atomic.Int64
		firstPID      int
	)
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
				if childStarts.Add(1) == 1 {
					firstPID = pid
				}
			},
		})
	}()

	restartBy := time.Now().Add(5 * time.Second)
	for {
		if beats.Load() >= 3 && childStarts.Load() >= 2 {
			break
		}
		if time.Now().After(restartBy) {
			t.Fatalf("expected gost restart after 500,500,302; beats=%d starts=%d firstPID=%d",
				beats.Load(), childStarts.Load(), firstPID)
		}
		time.Sleep(30 * time.Millisecond)
	}

	muLast := childStarts.Load()
	if muLast < 2 {
		t.Fatalf("child starts: %d want >= 2", muLast)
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
