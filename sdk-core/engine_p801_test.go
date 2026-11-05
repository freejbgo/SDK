//go:build linux

package sdkcore

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"testing"
)

func TestProbeCandidateOrderMatchesAccessPointsP801(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCertDNS(t, caCert, caKey, "node-a.example", []string{"node-a.example", "node-b.example"})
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

	spki := spkiSHA256HexFromTLSCert(t, nodeCert)
	apFirst := map[string]string{
		"host": "node-a.example", "dialAddr": "127.0.0.1", "region": "r1", "spkiSha256": spki,
	}
	apSecond := map[string]string{
		"host": "node-b.example", "dialAddr": "127.0.0.1", "region": "r2", "spkiSha256": spki,
	}

	var candidateOrder []bootstrapAccessPoint
	probeCandidateOrderObserver = func(ordered []bootstrapAccessPoint) {
		candidateOrder = append([]bootstrapAccessPoint(nil), ordered...)
	}
	t.Cleanup(func() { probeCandidateOrderObserver = nil })

	const localPort = 19892
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": 20001},
		},
		"accessPoints": []map[string]string{apFirst, apSecond},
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
	if len(candidateOrder) != 2 {
		t.Fatalf("candidate count = %d, want 2", len(candidateOrder))
	}
	if candidateOrder[0].Host != "node-a.example" || candidateOrder[1].Host != "node-b.example" {
		t.Fatalf("candidate order hosts = %q, %q; want node-a.example, node-b.example",
			candidateOrder[0].Host, candidateOrder[1].Host)
	}
	if tunnelSnap == nil || tunnelSnap.accessPoint.Host != "node-a.example" {
		t.Fatalf("selected access point host = %q, want node-a.example", tunnelSnap.accessPoint.Host)
	}
}
