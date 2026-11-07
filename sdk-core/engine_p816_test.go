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

func TestSameHostTwoDialAddrsProbeP816(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)
	spki := spkiSHA256HexFromTLSCert(t, nodeCert)

	localPort := tunnelTestLocalPort(t)
	sharedPort := mustSharedListenPort(t, "127.0.0.1", "::1")
	portStr := strconv.Itoa(sharedPort)
	var v4TCPAccepted atomic.Bool
	plainLn, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", portStr))
	if err != nil {
		t.Fatalf("plain listen: %v", err)
	}
	t.Cleanup(func() { _ = plainLn.Close() })
	go func() {
		for {
			c, err := plainLn.Accept()
			if err != nil {
				return
			}
			v4TCPAccepted.Store(true)
			go func(conn net.Conn) {
				_, _ = io.Copy(io.Discard, conn)
				_ = conn.Close()
			}(c)
		}
	}()

	var v6TLSHandshake atomic.Bool
	tlsLn, err := tls.Listen("tcp", net.JoinHostPort("::1", portStr), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("tls listen v6: %v", err)
	}
	t.Cleanup(func() { _ = tlsLn.Close() })
	go func() {
		for {
			c, err := tlsLn.Accept()
			if err != nil {
				return
			}
			v6TLSHandshake.Store(true)
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	v4Dial := nodeDialAddress("203.0.113.10", sharedPort)
	v6Dial := nodeDialAddress("2001:db8::1", sharedPort)
	setTunnelDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		var loopback string
		switch addr {
		case v4Dial:
			loopback = net.JoinHostPort("127.0.0.1", portStr)
		case v6Dial:
			loopback = net.JoinHostPort("::1", portStr)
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

	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": sharedPort},
		},
		"accessPoints": []map[string]string{
			{
				"host":       "node-a.example",
				"dialAddr":   "203.0.113.10",
				"region":     "r",
				"spkiSha256": spki,
			},
			{
				"host":       "node-a.example",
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

	got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")

	t.Run("init150", func(t *testing.T) {
		if got != 150 {
			t.Fatalf("Init = %d, want 150", got)
		}
	})
	t.Run("firstDialAddrTCPWithoutTLS", func(t *testing.T) {
		if !v4TCPAccepted.Load() {
			t.Fatal("203.0.113.10 stub never accepted a TCP connection")
		}
	})
	t.Run("secondDialAddrTLSHandshake", func(t *testing.T) {
		if !v6TLSHandshake.Load() {
			t.Fatal("2001:db8::1 stub never completed a TLS handshake")
		}
	})
}
