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
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunAlignForwardIPv4AndIPv6ClientsP648(t *testing.T) {
	const (
		ruleID     = "00000000-0000-4000-8000-000000000001"
		listenPt   = 27001
		originHost = "203.0.113.10"
		originPort = 37000
	)
	ruleName := "rule-" + ruleID
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"

	originLn, err := net.Listen("tcp", "127.0.0.1:37000")
	if err != nil {
		t.Fatalf("origin listen: %v", err)
	}
	defer originLn.Close()
	var originMu sync.Mutex
	pingCount := 0
	go acceptPingPongOrigin(t, originLn, &originMu, &pingCount)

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
	t.Setenv("SHIELD_FAKE_GOST_DIAL_REMAP", net.JoinHostPort(originHost, itoa(originPort))+"=127.0.0.1:37000")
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

	waitTCPReady(t, listenPt, 10*time.Second)

	deadline := time.Now().Add(5 * time.Second)
	v4OK, v6OK := false, false
	for {
		if !v4OK && tryPingPong(t, net.JoinHostPort("127.0.0.1", itoa(listenPt))) {
			v4OK = true
		}
		if !v6OK && tryPingPong(t, net.JoinHostPort("::1", itoa(listenPt))) {
			v6OK = true
		}
		if v4OK && v6OK {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout: ipv4 ok=%v ipv6 ok=%v", v4OK, v6OK)
		}
		time.Sleep(50 * time.Millisecond)
	}

	originMu.Lock()
	count := pingCount
	originMu.Unlock()
	if count < 2 {
		t.Fatalf("origin ping count: %d want >= 2", count)
	}

	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}
}

func acceptPingPongOrigin(t *testing.T, ln net.Listener, mu *sync.Mutex, count *int) {
	t.Helper()
	for {
		conn, err := ln.Accept()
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
			mu.Lock()
			*count++
			mu.Unlock()
			_, _ = c.Write([]byte("pong\n"))
		}(conn)
	}
}

func tryPingPong(t *testing.T, addr string) bool {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
	if err != nil {
		return false
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("ping\n")); err != nil {
		return false
	}
	buf := make([]byte, 8)
	n, err := io.ReadFull(conn, buf[:5])
	return err == nil && string(buf[:n]) == "pong\n"
}
