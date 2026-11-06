package agent_test

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunReportsGostNotOkWhenGetServicesFailsP650(t *testing.T) {
	const (
		ruleID = "00000000-0000-4000-8000-000000000001"
	)
	listenPt := freePort(t)
	ruleName := "rule-" + ruleID
	originPort := freePort(t)
	originAddr := net.JoinHostPort("127.0.0.1", itoa(originPort))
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
	var posted [][]byte
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		posted = append(posted, append([]byte(nil), raw...))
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

	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	t.Setenv("SHIELD_GOST_HANG_GET", "1")
	seed, _ := json.Marshal([]map[string]any{
		{
			"name": ruleName, "addr": gostListenAddr(listenPt),
			"forwarder": map[string]any{"nodes": []any{map[string]any{"addr": originAddr}}},
		},
	})
	t.Setenv("SHIELD_FAKE_GOST_SEED", string(seed))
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

	deadline := time.Now().Add(15 * time.Second)
	for {
		mu.Lock()
		n := len(posted)
		mu.Unlock()
		if n >= 2 {
			mu.Lock()
			payload, err := heartbeat.ParseInitialPayload(posted[1])
			mu.Unlock()
			if err == nil && !payload.GostOk && payload.ConfigEpoch == 1 &&
				payload.ListeningPorts != nil && len(payload.ListeningPorts) == 0 {
				break
			}
		}
		if time.Now().After(deadline) {
			mu.Lock()
			defer mu.Unlock()
			if len(posted) < 2 {
				t.Fatalf("heartbeat count: %d want >= 2", len(posted))
			}
			p, _ := heartbeat.ParseInitialPayload(posted[1])
			t.Fatalf("second heartbeat: epoch=%d gostOk=%v ports=%v", p.ConfigEpoch, p.GostOk, p.ListeningPorts)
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
