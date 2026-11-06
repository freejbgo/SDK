package agent_test

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
	"shield/node-agent/internal/shieldpaths"
)

func TestRunAlignPutWhenServerCertPathDiffersP661(t *testing.T) {
	runAlignPutOnceWhenServerTLSPathDiffers(t, "cert", "/etc/shield/server.crt", shieldpaths.ServerKey())
}

func TestRunAlignPutWhenServerKeyPathDiffersP661(t *testing.T) {
	runAlignPutOnceWhenServerTLSPathDiffers(t, "key", shieldpaths.ServerCert(), "/etc/shield/server.key")
}

func runAlignPutOnceWhenServerTLSPathDiffers(t *testing.T, which, seedCertFile, seedKeyFile string) {
	t.Helper()
	const (
		ruleID = "00000000-0000-4000-8000-000000000001"
	)
	listenPt := freePort(t)
	ruleName := "rule-" + ruleID
	originPort := freePort(t)
	originAddr := net.JoinHostPort("127.0.0.1", itoa(originPort))
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	caDir := filepath.Join(dir, "client-ca")
	if err := os.MkdirAll(caDir, 0o755); err != nil {
		t.Fatal(err)
	}
	serverCert := filepath.Join(dir, "server.crt")
	serverKey := filepath.Join(dir, "server.key")
	caPath := filepath.Join(caDir, ruleID+".crt")
	for _, p := range []string{serverCert, serverKey, caPath} {
		if err := os.WriteFile(p, []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SHIELD_CLIENT_CA_DIR", caDir)
	t.Setenv("SHIELD_SERVER_CERT", serverCert)
	t.Setenv("SHIELD_SERVER_KEY", serverKey)

	if which == "key" {
		seedCertFile = serverCert
	}
	if which == "cert" {
		seedKeyFile = serverKey
	}

	seed, _ := json.Marshal([]map[string]any{
		{
			"name": ruleName,
			"addr": gostListenAddr(listenPt),
			"listener": map[string]any{
				"type": "tls",
				"tls": map[string]any{
					"certFile": seedCertFile,
					"keyFile":  seedKeyFile,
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
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

	putCountPath := filepath.Join(dir, "put.count")
	t.Setenv("SHIELD_GOST_PUT_COUNT_FILE", putCountPath)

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

	deadline := time.Now().Add(12 * time.Second)
	for {
		if readCountFile(t, putCountPath) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("which=%s put=%d want put=1", which, readCountFile(t, putCountPath))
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
