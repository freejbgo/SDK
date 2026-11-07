package agent_test

import (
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
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunAlignStopsAfterDelete500P642(t *testing.T) {
	const (
		oldID  = "00000000-0000-4000-8000-000000000101"
		editID = "00000000-0000-4000-8000-000000000102"
		newID  = "00000000-0000-4000-8000-000000000103"
	)
	ruleOld := "rule-" + oldID
	ruleEdit := "rule-" + editID
	ruleNew := "rule-" + newID
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	originPort := freePort(t)
	lp := distinctFreePorts(t, 3)
	p1, p2, p3 := lp[0], lp[1], lp[2]
	originAddr := net.JoinHostPort("127.0.0.1", itoa(originPort))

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
	configureFakeGostAPI(t)
	t.Setenv("SHIELD_GOST_FAIL_DELETE_NAME", ruleOld)

	postCountPath := filepath.Join(dir, "post.count")
	putCountPath := filepath.Join(dir, "put.count")
	deleteCountPath := filepath.Join(dir, "delete.count")
	t.Setenv("SHIELD_GOST_POST_COUNT_FILE", postCountPath)
	t.Setenv("SHIELD_GOST_PUT_COUNT_FILE", putCountPath)
	t.Setenv("SHIELD_GOST_DELETE_COUNT_FILE", deleteCountPath)

	seed, _ := json.Marshal([]map[string]any{
		{
			"name": ruleOld, "addr": gostListenAddr(p1),
			"forwarder": map[string]any{"nodes": []any{map[string]any{"addr": originAddr}}},
		},
		{
			"name": ruleEdit, "addr": gostListenAddr(p2),
			"forwarder": map[string]any{"nodes": []any{map[string]any{"addr": originAddr}}},
		},
	})
	t.Setenv("SHIELD_FAKE_GOST_SEED", string(seed))

	apipassword.SetGenerateForTest(func() (string, error) { return "0123456789abcdef0123456789abcdef", nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 2,
		"services": []map[string]any{
			{
				"name": ruleNew, "listenPort": p3, "originHost": "127.0.0.1", "originPort": originPort,
				"instanceId": newID, "clientCaPem": caPem,
			},
			{
				"name": ruleEdit, "listenPort": p2, "originHost": "127.0.0.1", "originPort": originPort,
				"instanceId": editID, "clientCaPem": caPem,
			},
		},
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

	waitForGostAPIReady(t, 10*time.Second)
	waitUntil(t, 10*time.Second, "gost DELETE after failed sync", func() bool {
		n, err := tryReadCountFile(deleteCountPath)
		return err == nil && n >= 1
	})
	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}

	if got := readCountFile(t, deleteCountPath); got < 1 {
		t.Fatalf("DELETE count: %d want >= 1", got)
	}
	if got := readCountFile(t, postCountPath); got != 0 {
		t.Fatalf("POST count after failed DELETE: %d want 0", got)
	}
	if got := readCountFile(t, putCountPath); got != 0 {
		t.Fatalf("PUT count after failed DELETE: %d want 0", got)
	}
}
