package agent_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/gostapi"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunAlignKeepsNonRuleServiceDeletesRuleOldP643(t *testing.T) {
	const oldID = "00000000-0000-4000-8000-000000000101"
	ruleOld := "rule-" + oldID
	originPort := freePort(t)
	seedPort := freePort(t)
	originAddr := net.JoinHostPort("127.0.0.1", itoa(originPort))

	dir := t.TempDir()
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
	t.Setenv("SHIELD_CLIENT_CA_DIR", filepath.Join(dir, "client-ca"))
	t.Setenv("SHIELD_SERVER_CERT", filepath.Join(dir, "server.crt"))
	t.Setenv("SHIELD_SERVER_KEY", filepath.Join(dir, "server.key"))

	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	configureFakeGostAPI(t)

	seed, _ := json.Marshal([]map[string]any{
		{
			"name": "api", "addr": ":18081",
			"forwarder": map[string]any{"nodes": []any{map[string]any{"addr": "127.0.0.1:9"}}},
		},
		{
			"name": ruleOld, "addr": gostListenAddr(seedPort),
			"forwarder": map[string]any{"nodes": []any{map[string]any{"addr": originAddr}}},
		},
	})
	t.Setenv("SHIELD_FAKE_GOST_SEED", string(seed))

	apipassword.SetGenerateForTest(func() (string, error) { return "0123456789abcdef0123456789abcdef", nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services":    []any{},
	})
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	time.Sleep(900 * time.Millisecond)

	gostapi.AllowMutatingAPI()
	t.Setenv("GOST_API_PASSWORD", "0123456789abcdef0123456789abcdef")
	raw, err := gostapi.GetServices(context.Background())
	if err != nil {
		t.Fatalf("get services: %v", err)
	}
	names, err := gostapi.ParseServiceList(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	hasAPI, hasOld := false, false
	for _, s := range names {
		switch s.Name {
		case "api":
			hasAPI = true
		case ruleOld:
			hasOld = true
		}
	}
	if !hasAPI {
		t.Fatal("service api should remain after alignment")
	}
	if hasOld {
		t.Fatalf("service %s should be deleted", ruleOld)
	}

	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}
}
