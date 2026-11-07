//go:build linux

package sdkcore

import (
	"crypto/tls"
	"encoding/json"
	"net"
	"strconv"
	"strings"
	"testing"
)

func TestInitRejectsWrongSPKIP790(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	gotSPKI := spkiSHA256HexFromTLSCert(t, nodeCert)
	wrongSPKI := strings.Repeat("0", 64)
	if wrongSPKI == gotSPKI {
		t.Fatal("test setup: wrong SPKI must differ from node cert")
	}

	nodeLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{nodeCert},
	})
	if err != nil {
		t.Fatalf("node listen: %v", err)
	}
	t.Cleanup(func() { _ = nodeLn.Close() })
	nodePort := tcpListenerPort(t, nodeLn)
	go func() {
		for {
			c, err := nodeLn.Accept()
			if err != nil {
				return
			}
			_ = c
		}
	}()

	localPort := tunnelTestLocalPort(t)
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
		},
		"accessPoints": []map[string]string{
			{
				"host":       "node-a.example",
				"dialAddr":   "127.0.0.1",
				"region":     "r",
				"spkiSha256": wrongSPKI,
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
	t.Run("initCode", func(t *testing.T) {
		if got != 0 {
			t.Fatalf("Init = %d, want 0", got)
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
