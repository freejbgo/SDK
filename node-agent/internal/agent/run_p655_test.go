package agent_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunHeartbeatWaitsTenSecondsAfterSlowAlignEndP655(t *testing.T) {
	const ruleID = "00000000-0000-4000-8000-000000000001"
	ruleName := "rule-" + ruleID
	originPort := freePort(t)
	listenPt := freePort(t)
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name": ruleName, "listenPort": listenPt, "originHost": "127.0.0.1", "originPort": originPort,
				"instanceId": ruleID, "clientCaPem": caPem,
			},
		},
	})

	var mu sync.Mutex
	var postTimes []time.Time
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		mu.Lock()
		postTimes = append(postTimes, time.Now())
		mu.Unlock()
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	caDir := filepath.Join(dir, "client-ca")
	for _, p := range []string{
		filepath.Join(dir, "server.crt"),
		filepath.Join(dir, "server.key"),
	} {
		if err := os.WriteFile(p, []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SHIELD_CLIENT_CA_DIR", caDir)
	t.Setenv("SHIELD_SERVER_CERT", filepath.Join(dir, "server.crt"))
	t.Setenv("SHIELD_SERVER_KEY", filepath.Join(dir, "server.key"))
	t.Setenv("SHIELD_GOST_DELAY_GET_ON", "2")
	t.Setenv("SHIELD_GOST_DELAY_GET_MS", "3000")

	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	configureFakeGostAPI(t)

	apipassword.SetGenerateForTest(func() (string, error) { return "0123456789abcdef0123456789abcdef", nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

	var alignEnd time.Time
	alignDone := make(chan struct{}, 1)
	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config: nodeconfig.File{
				ControlURL: stub.URL,
				NodeID:     ruleID,
				SecretFile: secretPath,
			},
			GostBin:  fakeGost,
			WorkDir:  dir,
			Shutdown: stop,
			OnAlignAttempt: func(err error, elapsed time.Duration) {
				if err != nil || elapsed < 2500*time.Millisecond {
					return
				}
				mu.Lock()
				alignEnd = time.Now()
				mu.Unlock()
				select {
				case alignDone <- struct{}{}:
				default:
				}
			},
		})
	}()

	select {
	case <-alignDone:
	case <-time.After(30 * time.Second):
		t.Fatal("timeout waiting for slow alignment")
	}

	mu.Lock()
	end := alignEnd
	mu.Unlock()

	time.Sleep(time.Until(end.Add(9 * time.Second)))
	mu.Lock()
	afterNine := countPostsAfter(postTimes, end)
	mu.Unlock()
	if afterNine != 0 {
		t.Fatalf("posts within 9s after align end: %d want 0", afterNine)
	}

	time.Sleep(time.Until(end.Add(13 * time.Second)))
	mu.Lock()
	afterThirteen := countPostsAfter(postTimes, end)
	mu.Unlock()
	if afterThirteen < 1 {
		t.Fatalf("posts within 13s after align end: %d want >= 1", afterThirteen)
	}

	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}
}

func countPostsAfter(times []time.Time, after time.Time) int {
	n := 0
	for _, ts := range times {
		if ts.After(after) {
			n++
		}
	}
	return n
}
