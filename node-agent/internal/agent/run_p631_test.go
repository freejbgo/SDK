package agent_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/gostapi"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestApplyHeartbeatStatus302DisallowsGostAPIP631(t *testing.T) {
	gostapi.AllowMutatingAPI()
	code, stop := agent.ApplyHeartbeatStatusForTest(http.StatusFound)
	if stop || code != 0 {
		t.Fatalf("apply: code=%d stop=%v", code, stop)
	}
	if gostapi.MutatingAllowed() {
		t.Fatal("expected gost API disallowed after 302")
	}
}

func TestRunDoesNotFollow302ToRedirectTargetP631(t *testing.T) {
	var redirectHits atomic.Int32
	redirectTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer redirectTarget.Close()

	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", redirectTarget.URL+"/v1/node/heartbeat")
		w.WriteHeader(http.StatusFound)
	}))
	defer stub.Close()

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}

	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config: nodeconfig.File{
				ControlURL: stub.URL,
				NodeID:     "00000000-0000-4000-8000-000000000001",
				SecretFile: secretPath,
			},
			GostBin:  "/bin/true",
			WorkDir:  dir,
			Shutdown: stop,
		})
	}()

	time.Sleep(800 * time.Millisecond)
	if redirectHits.Load() != 0 {
		t.Fatalf("redirect target requests: %d want 0", redirectHits.Load())
	}
	select {
	case code := <-done:
		t.Fatalf("agent exited early: %d", code)
	default:
	}
	close(stop)
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("shutdown code: %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout on shutdown")
	}
}
