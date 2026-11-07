//go:build linux

package sdkcore

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func TestIPv4LiteralDialTargetP810(t *testing.T) {
	wantPort := mustFreeTCPPortOn(t, "127.0.0.1")
	wantAddr := net.JoinHostPort("203.0.113.10", strconv.Itoa(wantPort))
	t.Run("nodeDialAddressUnbracketed", func(t *testing.T) {
		got := nodeDialAddress("203.0.113.10", wantPort)
		if got != wantAddr {
			t.Fatalf("nodeDialAddress = %q, want %q", got, wantAddr)
		}
		if strings.Contains(got, "[") || strings.Contains(got, "]") {
			t.Fatalf("IPv4 dial target must not be bracketed, got %q", got)
		}
	})

	t.Run("initDialsUnbracketedIPv4", func(t *testing.T) {
		resetEngineGlobals(t)

		caCert, caKey, serverCAPEM := mustTunnelCA(t)
		nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
		clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
		pool := mustTunnelPool(t, serverCAPEM)

		nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
		localPort := tunnelTestLocalPort(t, nodePort)
		ln, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		t.Cleanup(func() { _ = ln.Close() })

		var accepted atomic.Bool
		go func() {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				accepted.Store(true)
				go func(client net.Conn) {
					_, _ = io.Copy(io.Discard, client)
					_ = client.Close()
				}(c)
			}
		}()

		wantDial := net.JoinHostPort("203.0.113.10", strconv.Itoa(nodePort))
		setTunnelDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
			if addr != wantDial {
				t.Errorf("dial addr = %q, want %q", addr, wantDial)
				return nil, context.Canceled
			}
			if strings.Contains(addr, "[") {
				t.Error("IPv4 dial must not use bracket host form")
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
		})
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

		if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
			t.Fatalf("Init = %d, want 150", got)
		}
		if !accepted.Load() {
			t.Fatal("node stub did not accept redirected dial")
		}
	})
}
