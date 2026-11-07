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

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunAlignSkipsPostWhenClientCAPathIsFileP645(t *testing.T) {
	const newID = "00000000-0000-4000-8000-000000000103"
	ruleNew := "rule-" + newID
	originPort := freePort(t)
	listenPt := freePort(t)
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"

	dir := t.TempDir()
	caPath := filepath.Join(dir, "client-ca")
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	if err := os.WriteFile(caPath, []byte("not-a-directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		filepath.Join(dir, "server.crt"),
		filepath.Join(dir, "server.key"),
	} {
		if err := os.WriteFile(p, []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SHIELD_CLIENT_CA_DIR", caPath)
	t.Setenv("SHIELD_SERVER_CERT", filepath.Join(dir, "server.crt"))
	t.Setenv("SHIELD_SERVER_KEY", filepath.Join(dir, "server.key"))

	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	configureFakeGostAPI(t)

	postCountPath := filepath.Join(dir, "post.count")
	t.Setenv("SHIELD_GOST_POST_COUNT_FILE", postCountPath)

	apipassword.SetGenerateForTest(func() (string, error) { return "0123456789abcdef0123456789abcdef", nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name": ruleNew, "listenPort": listenPt, "originHost": "127.0.0.1", "originPort": originPort,
				"instanceId": newID, "clientCaPem": caPem,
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
				NodeID:     "00000000-0000-4000-8000-000000000001",
				SecretFile: secretPath,
			},
			GostBin:           fakeGost,
			WorkDir:           dir,
			Shutdown:          stop,
			HeartbeatInterval: 200 * time.Millisecond,
		})
	}()

	waitForAlignSettled(t, &heartbeats, 2, 10*time.Second)
	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}

	if got := readCountFile(t, postCountPath); got != 0 {
		t.Fatalf("POST count: %d want 0", got)
	}
	crtPath := filepath.Join(caPath, newID+".crt")
	if _, err := os.ReadFile(crtPath); err == nil {
		t.Fatalf("%s should not exist when client-ca path is a file", crtPath)
	}
}
