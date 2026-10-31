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

func TestRunFailureCountResetsAfterSuccessfulAlignP636(t *testing.T) {
	var beats atomic.Int64
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch beats.Add(1) {
		case 1, 2, 4:
			w.WriteHeader(http.StatusInternalServerError)
		default:
			writeEmptyHeartbeatOK(w)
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

	var (
		childStarts atomic.Int64
		lastGostPID  int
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
				childStarts.Add(1)
				lastGostPID = pid
			},
			OnAlignAttempt: func(err error, elapsed time.Duration) {
				if err != nil {
					t.Errorf("align on HTTP 200: %v", err)
				}
			},
		})
	}()

	deadline := time.Now().Add(8 * time.Second)
	for {
		if beats.Load() >= 5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for heartbeat sequence, beats=%d", beats.Load())
		}
		time.Sleep(30 * time.Millisecond)
	}

	if n := childStarts.Load(); n != 1 {
		t.Fatalf("gost child start count: %d want 1 (no restart after single failure post-reset)", n)
	}
	if lastGostPID == 0 {
		t.Fatal("missing gost pid")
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
