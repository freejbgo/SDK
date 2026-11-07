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
	"shield/testwait"
)

func TestRunNoGostMutationsWhenGetServicesFailsP634(t *testing.T) {
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeEmptyHeartbeatOK(w)
	}))
	defer stub.Close()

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
	t.Setenv("SHIELD_GOST_HANG_GET", "1")
	t.Setenv("SHIELD_GOST_API_COUNT_FILE", apiCountPath)

	cfg := nodeconfig.File{
		ControlURL: stub.URL,
		NodeID:     "00000000-0000-4000-8000-000000000001",
		SecretFile: secretPath,
	}

	var (
		mu           sync.Mutex
		alignElapsed time.Duration
	)
	alignDone := make(chan struct{}, 1)
	stop := make(chan struct{})

	go func() {
		_ = agent.Run(agent.Options{
			Config:   cfg,
			GostBin:  fakeGost,
			WorkDir:  dir,
			Shutdown: stop,
			OnAlignAttempt: func(err error, elapsed time.Duration) {
				mu.Lock()
				alignElapsed = elapsed
				mu.Unlock()
				select {
				case alignDone <- struct{}{}:
				default:
				}
			},
		})
	}()

	testwait.WaitForStarted(t, alignDone, agentAlignAttemptTimeout, "align attempt did not finish within 7s")

	mu.Lock()
	elapsed := alignElapsed
	mu.Unlock()
	if elapsed >= 6*time.Second {
		t.Fatalf("heartbeat cycle took %v, want under 6s", elapsed)
	}
	if got := readCountFile(t, apiCountPath); got != 0 {
		t.Fatalf("gost API POST/PUT/DELETE count: %d want 0", got)
	}

	close(stop)
}
