//go:build linux

package sdkcore

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"strconv"
	"sync/atomic"
	"testing"
)

func TestProbeHitsFirstRulePortOnlyP813(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	var probeFirst, probeSecond atomic.Bool

	port1 := mustFreeTCPPortOn(t, "127.0.0.1")
	port2 := mustFreeTCPPortOn(t, "127.0.0.1")
	locals := distinctTunnelTestLocalPorts(t, 2, port1, port2)
	localPort1, localPort2 := locals[0], locals[1]
	p1 := strconv.Itoa(port1)
	p2 := strconv.Itoa(port2)
	lnNodePort1, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", p1), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen first node stub: %v", err)
	}
	t.Cleanup(func() { _ = lnNodePort1.Close() })
	go func() {
		for {
			c, err := lnNodePort1.Accept()
			if err != nil {
				return
			}
			probeFirst.Store(true)
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	lnNodePort2, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", p2), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen second node stub: %v", err)
	}
	t.Cleanup(func() { _ = lnNodePort2.Close() })
	go func() {
		for {
			c, err := lnNodePort2.Accept()
			if err != nil {
				return
			}
			probeSecond.Store(true)
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	setTunnelDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		var loopback string
		switch addr {
		case net.JoinHostPort("203.0.113.10", p1):
			loopback = net.JoinHostPort("127.0.0.1", p1)
		case net.JoinHostPort("203.0.113.10", p2):
			loopback = net.JoinHostPort("127.0.0.1", p2)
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
	})
	t.Cleanup(func() { tunnelDialContext = nil })

	spki := spkiSHA256HexFromTLSCert(t, nodeCert)
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort1, "nodePort": port1},
			{"id": "b", "localPort": localPort2, "nodePort": port2},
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
	t.Run("probeTLSOnFirstRuleNodePort", func(t *testing.T) {
		if !probeFirst.Load() {
			t.Fatal("first node stub did not complete TLS during probe")
		}
	})
	t.Run("noProbeOnSecondRuleNodePort", func(t *testing.T) {
		if probeSecond.Load() {
			t.Fatal("second node stub should not be used for probe")
		}
	})
}
