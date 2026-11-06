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
	"time"
)

func TestIPv6ProbeDialsFirstRuleNodePortP812(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-v6.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	var probe20001 atomic.Bool
	var local10000 atomic.Bool

	nodePort := mustFreeTCPPortOn(t, "::1")
	ln, err := tls.Listen("tcp", net.JoinHostPort("::1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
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

	probeBatchStarted = func(time.Time) {
		conn, err := net.Dial("tcp", "127.0.0.1:10000")
		if err == nil {
			local10000.Store(true)
			_ = conn.Close()
		}
	}
	t.Cleanup(func() { probeBatchStarted = nil })

	wantDial := nodeDialAddress("2001:db8::1", nodePort)
	tunnelDialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != wantDial {
			return nil, context.Canceled
		}
		raw, err := (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort("::1", strconv.Itoa(nodePort)))
		if err != nil {
			return nil, err
		}
		conn := tls.Client(raw, &tls.Config{
			Certificates: []tls.Certificate{clientCert},
			RootCAs:      pool,
			ServerName:   "node-v6.example",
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
			{"id": "a", "localPort": 10000, "nodePort": nodePort},
		},
		"accessPoints": []map[string]string{
			{
				"host":       "node-v6.example",
				"dialAddr":   "2001:db8::1",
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

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	t.Run("probeTLSOn20001", func(t *testing.T) {
		if !probe20001.Load() {
			t.Fatal("20001 stub did not complete TLS during probe")
		}
	})
	t.Run("noListenOn10000DuringProbe", func(t *testing.T) {
		if local10000.Load() {
			t.Fatal("local port 10000 accepted connection during probe")
		}
	})
}
