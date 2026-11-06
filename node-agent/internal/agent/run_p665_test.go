package agent_test

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunAlignPutWhenClientCABytesDifferSameLengthP665(t *testing.T) {
	const (
		ruleID = "00000000-0000-4000-8000-000000000001"
	)
	listenPt := freePort(t)
	ruleName := "rule-" + ruleID
	originPort := freePort(t)
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	stalePem := strings.Replace(caPem, "MIIB", "MIIC", 1)
	if len(stalePem) != len(caPem) {
		t.Fatal("test setup: stale pem must match length")
	}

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
	if err := os.WriteFile(caPath, []byte(stalePem), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("SHIELD_CLIENT_CA_DIR", caDir)
	t.Setenv("SHIELD_SERVER_CERT", serverCert)
	t.Setenv("SHIELD_SERVER_KEY", serverKey)

	putCountPath := filepath.Join(dir, "put.count")
	t.Setenv("SHIELD_GOST_PUT_COUNT_FILE", putCountPath)

	seed := seedRuleServiceJSON(t, ruleName, listenPt, serverCert, serverKey, caPath, net.JoinHostPort("127.0.0.1", itoa(originPort)))
	respBody := heartbeatServicesJSON(t, ruleName, listenPt, ruleID, caPem, originPort)

	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

	runAgentUntilCAContent(t, dir, secretPath, ruleID, stub.URL, seed, caPath, caPem)

	deadline := time.Now().Add(5 * time.Second)
	for readCountFile(t, putCountPath) != 1 {
		if time.Now().After(deadline) {
			t.Fatalf("put=%d want 1", readCountFile(t, putCountPath))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func seedRuleServiceJSON(t *testing.T, ruleName string, listenPort int, certFile, keyFile, caFile, origin string) string {
	t.Helper()
	seed, err := json.Marshal([]map[string]any{
		{
			"name": ruleName,
			"addr": gostListenAddr(listenPort),
			"listener": map[string]any{
				"type": "tls",
				"tls": map[string]any{
					"certFile": certFile,
					"keyFile":  keyFile,
					"caFile":   caFile,
				},
			},
			"forwarder": map[string]any{
				"nodes": []any{map[string]any{"addr": origin}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(seed)
}

func heartbeatServicesJSON(t *testing.T, ruleName string, listenPt int, ruleID, caPem string, originPort int) []byte {
	t.Helper()
	respBody, err := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name": ruleName, "listenPort": listenPt, "originHost": "127.0.0.1", "originPort": originPort,
				"instanceId": ruleID, "clientCaPem": caPem,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return respBody
}

func runAgentUntilCAContent(t *testing.T, dir, secretPath, ruleID, stubURL, seed, caPath, wantPem string) {
	t.Helper()
	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	t.Setenv("SHIELD_FAKE_GOST_SEED", seed)
	configureFakeGostAPI(t)

	apipassword.SetGenerateForTest(func() (string, error) { return "0123456789abcdef0123456789abcdef", nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config: nodeconfig.File{
				ControlURL: stubURL,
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
		raw, err := os.ReadFile(caPath)
		if err == nil && string(raw) == wantPem {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("ca content not updated: %v", err)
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
