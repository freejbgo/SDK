package agent_test

import (
	"fmt"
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

func TestRun302ResponseBodyDoesNotTriggerGostAPIP632(t *testing.T) {
	lp := distinctFreePorts(t, 2)
	addrA := gostListenAddr(lp[0])
	addrB := gostListenAddr(lp[1])
	serviceA := fmt.Sprintf(`{"configEpoch":1,"services":[{"name":"svc-a","addr":"%s","handler":{"type":"tcp","chain":"chain-0","auther":"instance-ca-1"},"listener":{"type":"tcp","chain":"chain-0","auther":"instance-ca-1"},"forwarder":{"nodes":[{"name":"origin","addr":"203.0.113.10:7000"}]},"status":{"createTime":"2020-01-01T00:00:00Z","state":"ready","events":[{"time":"2020-01-01T00:00:00Z","msg":"started"}]}}]}`, addrA)
	serviceB := fmt.Sprintf(`{"configEpoch":2,"services":[{"name":"svc-b","addr":"%s","handler":{"type":"tcp","chain":"chain-0","auther":"instance-ca-1"},"listener":{"type":"tcp","chain":"chain-0","auther":"instance-ca-1"},"forwarder":{"nodes":[{"name":"origin","addr":"203.0.113.10:7001"}]},"status":{"createTime":"2020-01-01T00:00:00Z","state":"ready","events":[{"time":"2020-01-01T00:00:00Z","msg":"started"}]}}]}`, addrB)

	redirectTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(serviceB))
	}))
	defer redirectTarget.Close()

	var heartbeats atomic.Uint32
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		heartbeats.Add(1)
		w.Header().Set("Location", redirectTarget.URL+"/v1/node/heartbeat")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusFound)
		_, _ = w.Write([]byte(serviceA))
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

	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config: nodeconfig.File{
				ControlURL: stub.URL,
				NodeID:     "00000000-0000-4000-8000-000000000001",
				SecretFile: secretPath,
			},
			GostBin:  fakeGost,
			WorkDir:  dir,
			Shutdown: stop,
		})
	}()

	waitUntil(t, 10*time.Second, ">= 1 control heartbeat", func() bool {
		return heartbeats.Load() >= 1
	})
	if got := readCountFile(t, apiCountPath); got != 0 {
		t.Fatalf("gost API POST/PUT/DELETE count: %d want 0", got)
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
