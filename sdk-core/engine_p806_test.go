//go:build linux

package sdkcore

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func startNodePingLogger(t *testing.T, addr string, cert tls.Certificate, sawPing *atomic.Bool) {
	t.Helper()
	ln, err := tls.Listen("tcp", addr, &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("listen %s: %v", addr, err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				defer client.Close()
				rd := bufio.NewReader(client)
				line, err := rd.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimSpace(line) == "ping" {
					sawPing.Store(true)
				}
				_, _ = client.Write([]byte("pong\n"))
			}(c)
		}
	}()
}

func TestRelayDialsRuleNodePortP806(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	portA := mustFreeTCPPortOn(t, "127.0.0.1")
	portB := mustFreeTCPPortOn(t, "127.0.0.1")
	var pingPortA, pingPortB atomic.Bool
	startNodePingLogger(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(portA)), nodeCert, &pingPortA)
	startNodePingLogger(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(portB)), nodeCert, &pingPortB)

	locals := distinctTunnelTestLocalPorts(t, 2, portA, portB)
	localA, localB := locals[0], locals[1]
	bootstrapBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localA, "nodePort": portA},
			{"id": "b", "localPort": localB, "nodePort": portB},
		},
		"accessPoints": []map[string]string{
			tunnelAccessPointRow(t, nodeCert),
		},
		"clientCertPem": string(clientCertPEM),
		"clientKeyPem":  string(clientKeyPEM),
		"serverCaPem":   string(serverCAPEM),
	})
	if err != nil {
		t.Fatalf("marshal bootstrap: %v", err)
	}

	cert, caPEM, err := shieldExampleCert()
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	stubLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("stub listen: %v", err)
	}
	t.Cleanup(func() { _ = stubLn.Close() })
	stubAddr := stubLn.Addr().String()
	stub := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(bootstrapBody)
		}),
	}
	go func() { _ = stub.Serve(stubLn) }()

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	bootstrapRoundTripper = &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "shield.example"},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	}
	SessionURL = "https://shield.example/v1/session"

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	time.Sleep(30 * time.Millisecond)

	t.Run("localRuleAHitsNodePortAOnly", func(t *testing.T) {
		pingPortA.Store(false)
		pingPortB.Store(false)
		local := dialLoopbackTLS(t, localA)
		if _, err := local.Write([]byte("ping\n")); err != nil {
			t.Fatalf("write: %v", err)
		}
		rd := bufio.NewReader(local)
		if line, err := rd.ReadString('\n'); err != nil || strings.TrimSpace(line) != "pong" {
			t.Fatalf("read pong: %v line=%q", err, line)
		}
		_ = local.Close()
		time.Sleep(20 * time.Millisecond)
		if !pingPortA.Load() {
			t.Fatal("rule A node stub did not receive ping")
		}
		if pingPortB.Load() {
			t.Fatal("rule B node stub received ping when dialing local rule A")
		}
	})

	t.Run("localRuleBHitsNodePortBOnly", func(t *testing.T) {
		pingPortA.Store(false)
		pingPortB.Store(false)
		local := dialLoopbackTLS(t, localB)
		if _, err := local.Write([]byte("ping\n")); err != nil {
			t.Fatalf("write: %v", err)
		}
		rd := bufio.NewReader(local)
		if line, err := rd.ReadString('\n'); err != nil || strings.TrimSpace(line) != "pong" {
			t.Fatalf("read pong: %v line=%q", err, line)
		}
		_ = local.Close()
		time.Sleep(20 * time.Millisecond)
		if !pingPortB.Load() {
			t.Fatal("rule B node stub did not receive ping")
		}
		if pingPortA.Load() {
			t.Fatal("rule A node stub received ping when dialing local rule B")
		}
	})
}
