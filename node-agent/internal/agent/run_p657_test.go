package agent_test

import (
	"context"
	"encoding/json"
	"fmt"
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

func TestRunAlignIPv6OriginAddrInForwarderP657(t *testing.T) {
	const (
		ruleID     = "00000000-0000-4000-8000-000000000001"
		originHost = "2001:db8::1"
	)
	listenPt := freePort(t)
	originPort := freePort(t)
	ruleName := "rule-" + ruleID
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	wantOrigin := fmt.Sprintf("[%s]:%d", originHost, originPort)

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name": ruleName, "listenPort": listenPt, "originHost": originHost, "originPort": originPort,
				"instanceId": ruleID, "clientCaPem": caPem,
			},
		},
	})
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

	time.Sleep(900 * time.Millisecond)

	gostapi.AllowMutatingAPI()
	t.Setenv("GOST_API_PASSWORD", "0123456789abcdef0123456789abcdef")
	raw, err := gostapi.GetServices(context.Background())
	if err != nil {
		t.Fatalf("get services: %v", err)
	}
	if got := serviceOriginFromList(t, raw, ruleName); got != wantOrigin {
		t.Fatalf("forwarder origin %q want %q", got, wantOrigin)
	}

	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}
}

func serviceOriginFromList(t *testing.T, raw []byte, name string) string {
	t.Helper()
	items, err := serviceItemsFromList(raw)
	if err != nil {
		t.Fatalf("parse services list: %v", err)
	}
	for _, item := range items {
		var meta struct {
			Name      string `json:"name"`
			Forwarder struct {
				Nodes []struct {
					Addr string `json:"addr"`
				} `json:"nodes"`
			} `json:"forwarder"`
		}
		if err := json.Unmarshal(item, &meta); err != nil {
			t.Fatalf("parse service: %v", err)
		}
		if meta.Name == name {
			if len(meta.Forwarder.Nodes) == 0 {
				t.Fatalf("service %q missing forwarder nodes", name)
			}
			return meta.Forwarder.Nodes[0].Addr
		}
	}
	t.Fatalf("service %q not found in gost list", name)
	return ""
}
