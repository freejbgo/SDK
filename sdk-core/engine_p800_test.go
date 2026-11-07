//go:build linux

package sdkcore

import (
	"crypto/tls"
	"encoding/json"
	"net"
	"strconv"
	"testing"
	"time"
)

func TestInitRejectsSlowTLSProbeWithinFourSecondsP800(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	plainLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = plainLn.Close() })
	nodePort := tcpListenerPort(t, plainLn)
	go func() {
		for {
			raw, err := plainLn.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				time.Sleep(3 * time.Second)
				srv := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{nodeCert}})
				_ = srv.Handshake()
				_ = srv.Close()
			}(raw)
		}
	}()

	localPort := tunnelTestLocalPort(t)
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
		},
		"accessPoints": []map[string]string{
			tunnelAccessPointRow(t, nodeCert),
		},
		"clientCertPem": string(clientCertPEM),
		"clientKeyPem":  string(clientKeyPEM),
		"serverCaPem":   string(serverCAPEM),
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	runBootstrapStub(t, body)

	start := time.Now()
	got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
	elapsed := time.Since(start)

	t.Run("initCode", func(t *testing.T) {
		if got != 0 {
			t.Fatalf("Init = %d, want 0", got)
		}
	})
	t.Run("withinFourSeconds", func(t *testing.T) {
		if elapsed > 4*time.Second {
			t.Fatalf("Init took %v, want <= 4s", elapsed)
		}
	})
	t.Run("state", func(t *testing.T) {
		if got := State(); got != 0 {
			t.Fatalf("State = %d, want 0", got)
		}
	})
	t.Run("noListen", func(t *testing.T) {
		if got := LocalPort(0); got != 0 {
			t.Fatalf("LocalPort(0) = %d, want 0", got)
		}
		conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(localPort)))
		if err == nil {
			_ = conn.Close()
			t.Fatalf("engine bound local port %d", localPort)
		}
	})
}
