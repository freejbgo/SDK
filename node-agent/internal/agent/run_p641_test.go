package agent_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/gostapi"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunAlignLogsDoNotLeakSecretsP641(t *testing.T) {
	const (
		ruleID      = "00000000-0000-4000-8000-000000000001"
		apiPassword = "0123456789abcdef0123456789abcdef"
		caMarker    = "P641CA-UNIQUE-BODY-MARKER-XY"
	)
	secret := nodesecret.ValidTestSecret()
	clientCaPem := "-----BEGIN CERTIFICATE-----\n" + caMarker + "\n-----END CERTIFICATE-----\n"
	if !strings.Contains(clientCaPem, "BEGIN CERTIFICATE") {
		t.Fatal("test fixture must include BEGIN CERTIFICATE")
	}

	originPort := freePort(t)
	listenPort := freePort(t)

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name":        "rule-" + ruleID,
				"listenPort":  listenPort,
				"originHost":  "127.0.0.1",
				"originPort":  originPort,
				"instanceId":  ruleID,
				"clientCaPem": clientCaPem,
			},
		},
	})
	var heartbeats atomic.Uint32
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		heartbeats.Add(1)
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, secret); err != nil {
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

	apipassword.SetGenerateForTest(func() (string, error) { return apiPassword, nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

	ruleName := "rule-" + ruleID

	var gostOut, gostErr bytes.Buffer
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
			GostChildStdout:   &gostOut,
			GostChildStderr:   &gostErr,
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

	combined := gostOut.String() + gostErr.String()
	forbidden := []string{secret, apiPassword, caMarker, clientCaPem}
	for _, s := range forbidden {
		if s == "" {
			continue
		}
		if strings.Contains(combined, s) {
			t.Fatalf("supervised output must not contain %q", s)
		}
	}
}

func TestRunAlignLogsDoNotLeakSecretsViaMainP641(t *testing.T) {
	const (
		ruleID      = "00000000-0000-4000-8000-000000000002"
		apiPassword = "fedcba9876543210fedcba9876543210"
		caMarker    = "P641MAIN-CA-MARKER-ZZ"
	)
	secret := nodesecret.ValidTestSecret()
	clientCaPem := "-----BEGIN CERTIFICATE-----\n" + caMarker + "\n-----END CERTIFICATE-----\n"

	originPort := freePort(t)
	listenPort := freePort(t)

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name":        "rule-" + ruleID,
				"listenPort":  listenPort,
				"originHost":  "127.0.0.1",
				"originPort":  originPort,
				"instanceId":  ruleID,
				"clientCaPem": clientCaPem,
			},
		},
	})
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "node.json")
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, secret); err != nil {
		t.Fatalf("secret: %v", err)
	}
	cfgJSON := `{"controlUrl":` + quote(stub.URL) + `,"nodeId":` + quote(ruleID) + `,"secretFile":` + quote(secretPath) + `}`
	if err := os.WriteFile(cfgPath, []byte(cfgJSON), 0o644); err != nil {
		t.Fatalf("config: %v", err)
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

	fakeGost := buildFakeGost(t)
	apiPort := freePort(t)
	bin := buildNodeAgent(t)

	cmd := exec.Command(bin, "run")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.Env = append(os.Environ(),
		"SHIELD_NODE_CONFIG="+cfgPath,
		"GOST_BIN="+fakeGost,
		"GOST_WORKDIR="+dir,
		"SHIELD_FAKE_GOST_PORT="+itoa(freePort(t)),
		"SHIELD_FAKE_GOST_API=1",
		"SHIELD_GOST_API_PORT="+itoa(apiPort),
		"SHIELD_CLIENT_CA_DIR="+caDir,
		"SHIELD_SERVER_CERT="+filepath.Join(dir, "server.crt"),
		"SHIELD_SERVER_KEY="+filepath.Join(dir, "server.key"),
		"SHIELD_TEST_GOST_API_PASSWORD="+apiPassword,
	)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	base := fmt.Sprintf("http://127.0.0.1:%d", apiPort)
	gostapi.SetAPIBaseURLForTest(base)
	gostapi.SetServicesURLForTest(base + "/config/services")
	t.Cleanup(func() {
		gostapi.SetAPIBaseURLForTest("")
		gostapi.SetServicesURLForTest("")
	})
	gostapi.AllowMutatingAPI()
	waitForGostAPIReady(t, 15*time.Second)
	waitForGostServices(t, 15*time.Second, func(_ []byte, names []gostapi.ServiceSummary) bool {
		for _, n := range names {
			if n.Name == "rule-"+ruleID {
				return true
			}
		}
		return false
	})
	_ = cmd.Process.Signal(syscall.SIGTERM)
	_ = cmd.Wait()

	combined := stdout.String() + stderr.String()
	for _, s := range []string{secret, apiPassword, caMarker, clientCaPem} {
		if strings.Contains(combined, s) {
			t.Fatalf("process output must not contain %q", s)
		}
	}
}
