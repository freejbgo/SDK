//go:build linux

package sdkcore

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"sync/atomic"
	"testing"
)

func TestProbeHitsFirstRulePortOnlyP813(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	var probe20001, probe20002 atomic.Bool

	ln20001, err := tls.Listen("tcp", "127.0.0.1:20001", &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen 20001: %v", err)
	}
	t.Cleanup(func() { _ = ln20001.Close() })
	go func() {
		for {
			c, err := ln20001.Accept()
			if err != nil {
				return
			}
			probe20001.Store(true)
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	ln20002, err := tls.Listen("tcp", "127.0.0.1:20002", &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen 20002: %v", err)
	}
	t.Cleanup(func() { _ = ln20002.Close() })
	go func() {
		for {
			c, err := ln20002.Accept()
			if err != nil {
				return
			}
			probe20002.Store(true)
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	tunnelDialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		var loopback string
		switch addr {
		case "203.0.113.10:20001":
			loopback = "127.0.0.1:20001"
		case "203.0.113.10:20002":
			loopback = "127.0.0.1:20002"
		default:
			return nil, context.Canceled
		}
		raw, err := (&net.Dialer{}).DialContext(ctx, network, loopback)
		if err != nil {
			return nil, err
		}
		conn := tls.Client(raw, &tls.Config{
			Certificates: []tls.Certificate{clientCert},
			RootCAs:      pool,
			ServerName:   "node-a.example",
		})
		if err := conn.HandshakeContext(ctx); err != nil {
			_ = raw.Close()
			return nil, err
		}
		return conn, nil
	}
	t.Cleanup(func() { tunnelDialContext = nil })

	spki := spkiSHA256HexFromTLSCert(t, nodeCert)
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": 10000, "nodePort": 20001},
			{"id": "b", "localPort": 10001, "nodePort": 20002},
		},
		"accessPoints": []map[string]string{
			{
				"host":       "node-a.example",
				"dialAddr":   "203.0.113.10",
				"region":     "r",
				"spkiSha256": spki,
			},
		},
		"clientCertPem": string(clientCertPEM),
		"clientKeyPem":  string(clientKeyPEM),
		"serverCaPem":   string(serverCAPEM),
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	runBootstrapStub(t, body)

	got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")

	t.Run("init150", func(t *testing.T) {
		if got != 150 {
			t.Fatalf("Init = %d, want 150", got)
		}
	})
	t.Run("probeTLSOn20001", func(t *testing.T) {
		if !probe20001.Load() {
			t.Fatal("20001 stub did not complete TLS during probe")
		}
	})
	t.Run("noProbeOn20002", func(t *testing.T) {
		if probe20002.Load() {
			t.Fatal("20002 stub should not be used for probe")
		}
	})
}
