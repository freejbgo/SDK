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
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunAlignCreatesForwardToOrigin7000P640(t *testing.T) {
	const (
		ruleID   = "00000000-0000-4000-8000-000000000001"
		listenPt = 27001
	)
	ruleName := "rule-" + ruleID

	originLn, err := net.Listen("tcp", "127.0.0.1:37000")
	if err != nil {
		t.Fatalf("origin listen: %v", err)
	}
	defer originLn.Close()
	var originMu sync.Mutex
	gotPing := false
	go func() {
		for {
			conn, err := originLn.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 8)
				n, err := io.ReadFull(c, buf[:5])
				if err != nil {
					return
				}
				if string(buf[:n]) != "ping\n" {
					return
				}
				originMu.Lock()
				gotPing = true
				originMu.Unlock()
				_, _ = c.Write([]byte("pong\n"))
			}(conn)
		}
	}()

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name":         ruleName,
				"listenPort":   listenPt,
				"originHost":   "127.0.0.1",
				"originPort":   37000,
				"instanceId":   ruleID,
				"clientCaPem":  "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n",
			},
		},
	})
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(respBody)
	}))
	defer stub.Close()

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	caDir := filepath.Join(dir, "client-ca")
	certPath := filepath.Join(dir, "server.crt")
	keyPath := filepath.Join(dir, "server.key")
	for _, p := range []string{certPath, keyPath} {
		if err := os.WriteFile(p, []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SHIELD_CLIENT_CA_DIR", caDir)
	t.Setenv("SHIELD_SERVER_CERT", certPath)
	t.Setenv("SHIELD_SERVER_KEY", keyPath)

	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	configureFakeGostAPI(t)

	cfg := nodeconfig.File{
		ControlURL: stub.URL,
		NodeID:     ruleID,
		SecretFile: secretPath,
	}

	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config:   cfg,
			GostBin:  fakeGost,
			WorkDir:  dir,
			Shutdown: stop,
		})
	}()

	deadline := time.Now().Add(10 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", itoa(listenPt)), 100*time.Millisecond)
		if err == nil {
			_, _ = conn.Write([]byte("ping\n"))
			buf := make([]byte, 8)
			n, readErr := io.ReadFull(conn, buf[:5])
			conn.Close()
			if readErr == nil && string(buf[:n]) == "pong\n" {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("timeout waiting for forward on :27001")
		}
		time.Sleep(50 * time.Millisecond)
	}

	originMu.Lock()
	ping := gotPing
	originMu.Unlock()
	if !ping {
		t.Fatal("origin on 7000 did not receive ping")
	}

	close(stop)
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("shutdown exit code: %d want 0", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}
}
