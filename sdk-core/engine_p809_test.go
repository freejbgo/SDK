//go:build linux

package sdkcore

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestIPv6DialTwoRulesNodePortsP809(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-v6.example")
	clientCert, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	pool := mustTunnelPool(t, serverCAPEM)

	var ping20001, ping20002 atomic.Bool
	startNodePingLogger(t, "[::1]:20001", nodeCert, &ping20001)
	startNodePingLogger(t, "[::1]:20002", nodeCert, &ping20002)

	tunnelDialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		var loopback string
		switch addr {
		case nodeDialAddress("2001:db8::1", 20001):
			loopback = net.JoinHostPort("::1", "20001")
		case nodeDialAddress("2001:db8::1", 20002):
			loopback = net.JoinHostPort("::1", "20002")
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
	const localA, localB = 10000, 10001
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localA, "nodePort": 20001},
			{"id": "b", "localPort": localB, "nodePort": 20002},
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
	time.Sleep(30 * time.Millisecond)

	t.Run("local10000Hits20001Only", func(t *testing.T) {
		ping20001.Store(false)
		ping20002.Store(false)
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
		if !ping20001.Load() {
			t.Fatal("20001 stub did not receive ping")
		}
		if ping20002.Load() {
			t.Fatal("20002 stub received ping from local 10000")
		}
	})

	t.Run("local10001Hits20002Only", func(t *testing.T) {
		ping20001.Store(false)
		ping20002.Store(false)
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
		if !ping20002.Load() {
			t.Fatal("20002 stub did not receive ping")
		}
		if ping20001.Load() {
			t.Fatal("20001 stub received ping from local 10001")
		}
	})
}
