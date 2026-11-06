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

func TestProbeClosesConnectionAfterTLSP815(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	var handshakeDone atomic.Bool
	var probeClosedFlag atomic.Bool
	var probeClosingFlag atomic.Bool
	probeConnectionClosing = func() {
		probeClosingFlag.Store(true)
	}
	t.Cleanup(func() { probeConnectionClosing = nil })

	nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
	localPort := tunnelTestLocalPort(t)
	ln, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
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
			go func(client net.Conn) {
				defer client.Close()
				handshakeDone.Store(true)
				_, _ = io.Copy(io.Discard, client)
				probeClosedFlag.Store(true)
			}(c)
		}
	}()

	tunnelDialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != net.JoinHostPort("203.0.113.10", strconv.Itoa(nodePort)) {
			return nil, context.Canceled
		}
		raw, err := (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)))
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
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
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

	initDone := make(chan int, 1)
	go func() {
		initDone <- Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
	}()

	deadline := time.After(5 * time.Second)
	for !probeClosingFlag.Load() {
		select {
		case got := <-initDone:
			t.Fatalf("Init returned %d before probe began closing", got)
		case <-deadline:
			t.Fatal("timed out waiting for probe to close")
		default:
			time.Sleep(time.Millisecond)
		}
	}

	got := <-initDone

	t.Run("init150", func(t *testing.T) {
		if got != 150 {
			t.Fatalf("Init = %d, want 150", got)
		}
	})
	t.Run("probeClosedBeforeInitReturned", func(t *testing.T) {
		if !handshakeDone.Load() {
			t.Fatal("TLS handshake never completed on stub")
		}
		if !probeClosingFlag.Load() {
			t.Fatal("probe did not signal close before Init returned")
		}
	})
	t.Run("stubSeesClosedConnection", func(t *testing.T) {
		deadline := time.Now().Add(500 * time.Millisecond)
		for !probeClosedFlag.Load() && time.Now().Before(deadline) {
			time.Sleep(5 * time.Millisecond)
		}
		if !probeClosedFlag.Load() {
			t.Fatal("stub did not observe probe connection close")
		}
	})
}
