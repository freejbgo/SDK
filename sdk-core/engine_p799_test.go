//go:build linux

package sdkcore

import (
	"encoding/json"
	"net"
	"strconv"
	"testing"
)

func TestInitRejectsWhenAllProbesFailP799(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	localPort := tunnelTestLocalPort(t)
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": bootstrapStubNodePort},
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
