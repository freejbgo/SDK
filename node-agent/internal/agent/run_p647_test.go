package agent_test

import (
	"encoding/json"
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

func TestRunAlignWorkDirHasNoLegacyPemFilesP647(t *testing.T) {
	const ruleID = "00000000-0000-4000-8000-000000000001"
	ruleName := "rule-" + ruleID
	originPort := freePort(t)
	listenPt := freePort(t)
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"

	dir := t.TempDir()
	workDir := filepath.Join(dir, "gost-work")
	if err := os.Mkdir(workDir, 0o755); err != nil {
		t.Fatal(err)
	}
	caDir := filepath.Join(dir, "client-ca")
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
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
	configureFakeGostAPI(t)

	apipassword.SetGenerateForTest(func() (string, error) { return "0123456789abcdef0123456789abcdef", nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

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
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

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
			WorkDir:           workDir,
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
	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}

	for _, name := range []string{"cert.pem", "key.pem", "ca.pem"} {
		path := filepath.Join(workDir, name)
		if _, err := os.Stat(path); err == nil {
			t.Fatalf("%s should not exist in gost work dir", path)
		} else if !os.IsNotExist(err) {
			t.Fatalf("stat %s: %v", path, err)
		}
	}
}
