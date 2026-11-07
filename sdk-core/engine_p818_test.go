//go:build linux

package sdkcore

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"strconv"
	"testing"
	"time"
)

func TestRelayDialTimeoutClosesLocalP818(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	localPort := tunnelTestLocalPort(t)

	nodePort := mustFreeTCPPortOn(t, "127.0.0.1")
	tlsLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)), &tls.Config{Certificates: []tls.Certificate{nodeCert}})
	if err != nil {
		t.Fatalf("tls listen: %v", err)
	}
	go func() {
		for {
			c, err := tlsLn.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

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

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	_ = tlsLn.Close()
	releaseTCPListenPort(t, nodePort)

	plainLn, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(nodePort)))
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
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
			}(c)
		}
	}()

	local := dialLoopbackTLS(t, localPort)
	pingAt := time.Now()
	if _, err := local.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write ping: %v", err)
	}

	_ = local.SetReadDeadline(time.Now().Add(6 * time.Second))
	buf := make([]byte, 64)
	_, readErr := local.Read(buf)
	closedAt := time.Now()
	elapsed := closedAt.Sub(pingAt)

	t.Run("closesWithin4sOfPing", func(t *testing.T) {
		if elapsed > 4*time.Second {
			t.Fatalf("local connection stayed open for %v after ping, want close within 4s", elapsed)
		}
		if readErr == nil {
			t.Fatal("expected local connection to close after failed node dial")
		}
	})
	t.Run("stateStill150", func(t *testing.T) {
		if got := State(); got != 150 {
			t.Fatalf("State = %d, want 150", got)
		}
	})
}
