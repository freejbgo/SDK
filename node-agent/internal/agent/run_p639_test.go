package agent_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunExits2AfterTwo500Then401WithoutGostRestartP639(t *testing.T) {
	var beats atomic.Int64
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch beats.Add(1) {
		case 1, 2:
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusUnauthorized)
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

	cfg := nodeconfig.File{
		ControlURL: stub.URL,
		NodeID:     "00000000-0000-4000-8000-000000000001",
		SecretFile: secretPath,
	}

	var mu sync.Mutex
	starts := 0
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config:            cfg,
			GostBin:           fakeGost,
			WorkDir:           dir,
			HeartbeatInterval: 120 * time.Millisecond,
			OnChildStart: func(pid int) {
				mu.Lock()
				starts++
				mu.Unlock()
			},
		})
	}()

	waitTCPReady(t, listenPort, 5*time.Second)

	select {
	case code := <-done:
		if code != 2 {
			t.Fatalf("exit code: %d want 2", code)
		}
	case <-time.After(15 * time.Second):
		t.Fatalf("timeout waiting for exit; beats=%d", beats.Load())
	}

	mu.Lock()
	nStarts := starts
	mu.Unlock()
	if nStarts != 1 {
		t.Fatalf("gost start count: %d want 1 (401 must not trigger restart)", nStarts)
	}
	waitPortClosed(t, listenPort, 5*time.Second)
}
