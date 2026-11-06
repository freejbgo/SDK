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

func TestRunAlignPutWhenOriginPortChangesP656(t *testing.T) {
	const (
		ruleID   = "00000000-0000-4000-8000-000000000001"
		listenPt = 27001
	)
	ruleName := "rule-" + ruleID
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"

	origin7000, err := net.Listen("tcp", "127.0.0.1:37000")
	if err != nil {
		t.Fatalf("origin 7000: %v", err)
	}
	defer origin7000.Close()
	origin7002, err := net.Listen("tcp", "127.0.0.1:37002")
	if err != nil {
		t.Fatalf("origin 7002: %v", err)
	}
	defer origin7002.Close()

	var mu sync.Mutex
	got7002 := false
	go acceptPingMark(t, origin7000, &mu, new(bool))
	go acceptPingMark(t, origin7002, &mu, &got7002)

	respEpoch1, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name": ruleName, "listenPort": listenPt, "originHost": "127.0.0.1", "originPort": 37000,
				"instanceId": ruleID, "clientCaPem": caPem,
			},
		},
	})
	respEpoch2, _ := json.Marshal(map[string]any{
		"configEpoch": 2,
		"services": []map[string]any{
			{
				"name": ruleName, "listenPort": listenPt, "originHost": "127.0.0.1", "originPort": 37002,
				"instanceId": ruleID, "clientCaPem": caPem,
			},
		},
	})

	var postTimes []time.Time
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		mu.Lock()
		postTimes = append(postTimes, time.Now())
		body := respEpoch1
		if len(postTimes) >= 2 {
			body = respEpoch2
		}
		mu.Unlock()
		writeHeartbeatOK(w, body)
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

	putCountPath := filepath.Join(dir, "put.count")
	t.Setenv("SHIELD_GOST_PUT_COUNT_FILE", putCountPath)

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

	waitTCPReady(t, listenPt, 10*time.Second)
	if !tryPingPong(t, net.JoinHostPort("127.0.0.1", itoa(listenPt))) {
		t.Fatal("forward to 7000 not ready")
	}

	deadline := time.Now().Add(12 * time.Second)
	for {
		mu.Lock()
		posts := len(postTimes)
		mu.Unlock()
		if posts >= 2 && readCountFile(t, putCountPath) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("posts=%d put=%d want posts>=2 put=1", posts, readCountFile(t, putCountPath))
		}
		time.Sleep(50 * time.Millisecond)
	}

	echoDeadline := time.Now().Add(5 * time.Second)
	for {
		_ = tryPingPong(t, net.JoinHostPort("127.0.0.1", itoa(listenPt)))
		mu.Lock()
		ok := got7002
		mu.Unlock()
		if ok {
			break
		}
		if time.Now().After(echoDeadline) {
			t.Fatal("origin 7002 did not receive ping after port change")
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

func acceptPingMark(t *testing.T, ln net.Listener, mu *sync.Mutex, flag *bool) {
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
			if err != nil || string(buf[:n]) != "ping\n" {
				return
			}
			mu.Lock()
			*flag = true
			mu.Unlock()
			_, _ = c.Write([]byte("pong\n"))
		}(conn)
	}
}
