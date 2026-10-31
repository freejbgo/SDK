package agent_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunRestartsGostAfterThreeAlignmentFailuresP635(t *testing.T) {
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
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

	var (
		mu   sync.Mutex
		pids []int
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
				mu.Lock()
				pids = append(pids, pid)
				mu.Unlock()
			},
		})
	}()

	restartBy := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(pids)
		first, last := 0, 0
		if n > 0 {
			first = pids[0]
			last = pids[n-1]
		}
		mu.Unlock()
		if n >= 2 && last != first {
			break
		}
		if time.Now().After(restartBy) {
			t.Fatalf("expected new gost pid after 3 alignment failures within 5s, pids=%v", pids)
		}
		time.Sleep(30 * time.Millisecond)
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
