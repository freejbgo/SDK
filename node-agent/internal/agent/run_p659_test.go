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

func TestRunAlignPutOnceWhenOriginChangesSameConfigEpochP659(t *testing.T) {
	const (
		ruleID = "00000000-0000-4000-8000-000000000001"
		epoch  = 5
	)
	listenPt := freePort(t)
	ruleName := "rule-" + ruleID
	originPort1 := freePort(t)
	originPort2 := freePort(t)
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"

	respEpoch1, _ := json.Marshal(map[string]any{
		"configEpoch": epoch,
		"services": []map[string]any{
			{
				"name": ruleName, "listenPort": listenPt, "originHost": "127.0.0.1", "originPort": originPort1,
				"instanceId": ruleID, "clientCaPem": caPem,
			},
		},
	})
	respEpoch2, _ := json.Marshal(map[string]any{
		"configEpoch": epoch,
		"services": []map[string]any{
			{
				"name": ruleName, "listenPort": listenPt, "originHost": "127.0.0.1", "originPort": originPort2,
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
		body := respEpoch1
		if len(postTimes) >= 2 {
			body = respEpoch2
		}
		mu.Unlock()
		writeHeartbeatOK(w, body)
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

	putCountPath := filepath.Join(dir, "put.count")
	t.Setenv("SHIELD_GOST_PUT_COUNT_FILE", putCountPath)

	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	configureFakeGostAPI(t)

	apipassword.SetGenerateForTest(func() (string, error) { return "0123456789abcdef0123456789abcdef", nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config: nodeconfig.File{
				ControlURL: stub.URL,
				NodeID:     ruleID,
				SecretFile: secretPath,
			},
			GostBin:           fakeGost,
			WorkDir:           dir,
			Shutdown:          stop,
			HeartbeatInterval: 200 * time.Millisecond,
		})
	}()

	deadline := time.Now().Add(12 * time.Second)
	for {
		mu.Lock()
		posts := len(postTimes)
		mu.Unlock()
		if posts >= 2 && readCountFile(t, putCountPath) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("posts=%d put=%d want posts>=2 put=1", posts, readCountFile(t, putCountPath))
		}
		time.Sleep(50 * time.Millisecond)
	}

	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}
}
