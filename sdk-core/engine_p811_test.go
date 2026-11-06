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

func TestProbeDialsFirstRuleNodePortOnlyP811(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	var probe20001, probe20002 atomic.Bool
	var local10000 atomic.Bool

	localProbePort := mustFreeTCPPortOn(t, "127.0.0.1")
	secondLocalPort := mustFreeTCPPortOn(t, "127.0.0.1")
	localProbePortStr := strconv.Itoa(localProbePort)

	port1 := mustFreeTCPPortOn(t, "127.0.0.1")
	port2 := mustFreeTCPPortOn(t, "127.0.0.1")
	p1 := strconv.Itoa(port1)
	p2 := strconv.Itoa(port2)
	ln20001, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", p1), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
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

	ln20002, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", p2), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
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

	probeBatchStarted = func(time.Time) {
		conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", localProbePortStr))
		if err == nil {
			local10000.Store(true)
			_ = conn.Close()
		}
	}
	t.Cleanup(func() { probeBatchStarted = nil })

	tunnelDialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		want1 := net.JoinHostPort("203.0.113.10", p1)
		want2 := net.JoinHostPort("203.0.113.10", p2)
		if addr != want1 && addr != want2 {
			return nil, context.Canceled
		}
		loopback := net.JoinHostPort("127.0.0.1", p1)
		if addr == want2 {
			loopback = net.JoinHostPort("127.0.0.1", p2)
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
			{"id": "a", "localPort": localProbePort, "nodePort": port1},
			{"id": "b", "localPort": secondLocalPort, "nodePort": port2},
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

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	t.Run("probeUsed20001", func(t *testing.T) {
		if !probe20001.Load() {
			t.Fatal("20001 stub did not complete TLS during probe")
		}
	})
	t.Run("not20002DuringProbe", func(t *testing.T) {
		if probe20002.Load() {
			t.Fatal("20002 stub should not be used for probe")
		}
	})
	t.Run("noLocalProbePortDialDuringProbe", func(t *testing.T) {
		if local10000.Load() {
			t.Fatalf("local port %d accepted connection during probe", localProbePort)
		}
	})
}
