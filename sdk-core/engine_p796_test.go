//go:build linux

package sdkcore

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"testing"
	"time"
)

func TestInitAcceptsNotAfterWithinSkewP796(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	notBefore := time.Now().Add(-24 * time.Hour)
	notAfter := time.Now().Add(-60 * time.Second)
	nodeCert := mustTunnelServerCertDNSValidity(t, caCert, caKey, "node-a.example", []string{"node-a.example"}, notBefore, notAfter)
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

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
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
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

	got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
	if got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}
	if got := State(); got != 150 {
		t.Fatalf("State = %d, want 150", got)
	}
}
