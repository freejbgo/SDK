package agent_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"shield/testwait"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/gostapi"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunKeepsRunningOnHeartbeat500NoGostAPIP630(t *testing.T) {
	var heartbeats atomic.Uint32
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		heartbeats.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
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
	t.Setenv("SHIELD_GOST_API_COUNT_FILE", apiCountPath)

	cfg := nodeconfig.File{
		ControlURL: stub.URL,
		NodeID:     "00000000-0000-4000-8000-000000000001",
		SecretFile: secretPath,
	}

	gostapi.AllowMutatingAPI()
	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config:   cfg,
			GostBin:  fakeGost,
			WorkDir:  dir,
			Shutdown: stop,
		})
	}()

	testwait.PollUntil(t, 10*time.Second, ">= 1 control heartbeat", func() bool {
		return heartbeats.Load() >= 1
	})
	testwait.PollUntil(t, 10*time.Second, "gost mutating API disabled after HTTP 500", func() bool {
		return !gostapi.MutatingAllowed()
	})

	select {
	case code := <-done:
		t.Fatalf("agent exited early with code %d on HTTP 500", code)
	default:
	}

	if gostapi.MutatingAllowed() {
		t.Fatal("gost mutating API should be disallowed after HTTP 500")
	}
	pollGostAPICountZero(t, apiCountPath, 5*time.Second)

	close(stop)
	waitAgentExitZero(t, done, agentShutdownTimeout)
}

func readCountFile(t *testing.T, path string) int {
	t.Helper()
	n, err := tryReadCountFile(path)
	if err != nil {
		t.Fatalf("read api count: %v", err)
	}
	return n
}

func pollGostAPICountZero(t *testing.T, path string, timeout time.Duration) {
	t.Helper()
	testwait.PollUntil(t, timeout, "gost API count 0", func() bool {
		n, err := tryReadCountFile(path)
		return err == nil && n == 0
	})
}

func tryReadCountFile(path string) (int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		return 0, err
	}
	return n, nil
}
