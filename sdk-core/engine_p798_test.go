//go:build linux

package sdkcore

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"testing"
)

func TestNodeVerifyRootsOnlyServerCaP798(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	nodeLn, err := tls.Listen("tcp", "127.0.0.1:20001", &tls.Config{
		Certificates: []tls.Certificate{nodeCert},
	})
	if err != nil {
		t.Fatalf("node listen: %v", err)
	}
	t.Cleanup(func() { _ = nodeLn.Close() })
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

	wantRoots, ok := serverTrustRootsFromPEM(string(serverCAPEM))
	if !ok {
		t.Fatal("serverTrustRootsFromPEM failed")
	}

	var captured *x509.CertPool
	nodeVerifyRootsObserver = func(roots *x509.CertPool) {
		if captured == nil {
			captured = roots
		}
	}
	t.Cleanup(func() { nodeVerifyRootsObserver = nil })

	const localPort = 19895
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": 20001},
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
	if captured == nil {
		t.Fatal("node verify never observed Roots")
	}
	if n := len(captured.Subjects()); n != 1 {
		t.Fatalf("Roots Subjects = %d, want 1", n)
	}
	if !captured.Equal(wantRoots) {
		t.Fatal("Roots pool is not exactly serverCaPem trust anchor")
	}
}
