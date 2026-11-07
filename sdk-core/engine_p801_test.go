//go:build linux

package sdkcore

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"sync/atomic"
	"testing"
)

func TestProbeCandidateOrderMatchesAccessPointsP801(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCertDNS(t, caCert, caKey, "node-a.example", []string{"node-a.example", "node-b.example"})
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	// Both probes dial concurrently and sort by elapsed time when equal can follow either
	// completion order. Block both TCP accepts at the same barrier so TLS+verify timing matches
	// and ordering stays tied to accessPoints order (ordinal tie-break).
	gate := make(chan struct{})
	var nConn int32

	plainLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("node listen: %v", err)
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
				if atomic.AddInt32(&nConn, 1) == 2 {
					close(gate)
				}
				<-gate
				srv := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{nodeCert}})
				if err := srv.Handshake(); err != nil {
					_ = c.Close()
					return
				}
				_, _ = io.Copy(io.Discard, srv)
				_ = srv.Close()
			}(raw)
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

	localPort := tunnelTestLocalPort(t)
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": nodePort},
		},
		"accessPoints":  []map[string]string{apFirst, apSecond},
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
