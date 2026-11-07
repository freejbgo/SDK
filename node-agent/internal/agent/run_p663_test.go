package agent_test

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"shield/node-agent/internal/gostapi"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunAlignPreservesClientCAMtimeWhenBytesMatchP663(t *testing.T) {
	const (
		ruleID = "00000000-0000-4000-8000-000000000001"
	)
	listenPt := freePort(t)
	ruleName := "rule-" + ruleID
	originPort := freePort(t)
	originAddr := net.JoinHostPort("127.0.0.1", itoa(originPort))
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	wantMtime := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	caDir := filepath.Join(dir, "client-ca")
	if err := os.MkdirAll(caDir, 0o755); err != nil {
		t.Fatal(err)
	}
	caPath := filepath.Join(caDir, ruleID+".crt")
	serverCert := filepath.Join(dir, "server.crt")
	serverKey := filepath.Join(dir, "server.key")
	for _, p := range []string{serverCert, serverKey} {
		if err := os.WriteFile(p, []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(caPath, []byte(caPem), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(caPath, wantMtime, wantMtime); err != nil {
		t.Fatal(err)
	}

	t.Setenv("SHIELD_CLIENT_CA_DIR", caDir)
	t.Setenv("SHIELD_SERVER_CERT", serverCert)
	t.Setenv("SHIELD_SERVER_KEY", serverKey)

	seed, _ := json.Marshal([]map[string]any{
		{
			"name": ruleName,
			"addr": gostListenAddr(listenPt),
			"listener": map[string]any{
				"type": "tls",
				"tls": map[string]any{
					"certFile": serverCert,
					"keyFile":  serverKey,
					"caFile":   caPath,
				},
			},
			"forwarder": map[string]any{
				"nodes": []any{map[string]any{"addr": originAddr}},
			},
		},
	})

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name": ruleName, "listenPort": listenPt, "originHost": "127.0.0.1", "originPort": originPort,
				"instanceId": ruleID, "clientCaPem": caPem,
			},
		},
	})
	var heartbeats atomic.Uint32
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		heartbeats.Add(1)
		_, _ = io.ReadAll(r.Body)
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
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

	waitForAlignSettled(t, &heartbeats, 2, 10*time.Second)
	waitForGostServices(t, 10*time.Second, func(_ []byte, names []gostapi.ServiceSummary) bool {
		for _, n := range names {
			if n.Name == ruleName {
				return true
			}
		}
		return false
	})

	raw, err := os.ReadFile(caPath)
	if err != nil {
		t.Fatalf("read ca: %v", err)
	}
	if string(raw) != caPem {
		t.Fatalf("ca bytes changed")
	}
	st, err := os.Stat(caPath)
	if err != nil {
		t.Fatalf("stat ca: %v", err)
	}
	if !st.ModTime().UTC().Equal(wantMtime) {
		t.Fatalf("ca mtime %v want %v", st.ModTime().UTC(), wantMtime)
	}

	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}
}
