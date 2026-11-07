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

	var probeNodePort1, probeNodePort2 atomic.Bool
	var dialLocalProbePortSucceeds atomic.Bool

	port1 := mustFreeTCPPortOn(t, "127.0.0.1")
	port2 := mustFreeTCPPortOn(t, "127.0.0.1")
	locals := distinctTunnelTestLocalPorts(t, 2, port1, port2)
	localProbePort, secondLocalPort := locals[0], locals[1]
	localProbePortStr := strconv.Itoa(localProbePort)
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
			probeNodePort1.Store(true)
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
			probeNodePort2.Store(true)
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	probeBatchStarted = func(time.Time) {
		conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", localProbePortStr))
		if err == nil {
			dialLocalProbePortSucceeds.Store(true)
			_ = conn.Close()
		}
	}
	t.Cleanup(func() { probeBatchStarted = nil })

	setTunnelDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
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
	})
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

	t.Run("probeUsesFirstRuleNodePort", func(t *testing.T) {
		if !probeNodePort1.Load() {
			t.Fatal("first node stub did not complete TLS during probe")
		}
	})
	t.Run("secondRuleNodePortUnusedDuringProbe", func(t *testing.T) {
		if probeNodePort2.Load() {
			t.Fatal("second node stub should not be used for probe")
		}
	})
	t.Run("noLocalProbePortDialDuringProbe", func(t *testing.T) {
		if dialLocalProbePortSucceeds.Load() {
			t.Fatalf("local port %d accepted connection during probe", localProbePort)
		}
	})
}
