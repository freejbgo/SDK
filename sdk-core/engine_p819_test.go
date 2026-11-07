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

func startTLSNodeStub(t *testing.T, addr string, cert tls.Certificate) net.Listener {
	t.Helper()
	ln, err := tls.Listen("tcp", addr, &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("tls listen %s: %v", addr, err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()
	return ln
}

func startPlainNodeStub(t *testing.T, addr string) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("plain listen %s: %v", addr, err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
			}(c)
		}
	}()
	return ln
}

func TestRelayConnectionBudgetClosesLocalP819(t *testing.T) {
	hosts := []string{"127.0.0.1", "127.0.0.2", "127.0.0.3", "127.0.0.4"}
	for _, h := range hosts[1:] {
		ln, err := net.Listen("tcp", net.JoinHostPort(h, "0"))
		if err != nil {
			t.Skipf("%s not available: %v", h, err)
		}
		_ = ln.Close()
	}

	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	cert1 := mustTunnelServerCert(t, caCert, caKey, "ap1.example")
	cert2 := mustTunnelServerCert(t, caCert, caKey, "ap2.example")
	cert3 := mustTunnelServerCert(t, caCert, caKey, "ap3.example")
	cert4 := mustTunnelServerCert(t, caCert, caKey, "ap4.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	sharedPort := mustSharedListenPortHosts(t, hosts...)
	portStr := strconv.Itoa(sharedPort)
	tlsListeners := []net.Listener{
		startTLSNodeStub(t, net.JoinHostPort(hosts[0], portStr), cert1),
		startTLSNodeStub(t, net.JoinHostPort(hosts[1], portStr), cert2),
		startTLSNodeStub(t, net.JoinHostPort(hosts[2], portStr), cert3),
		startTLSNodeStub(t, net.JoinHostPort(hosts[3], portStr), cert4),
	}
	t.Cleanup(func() {
		for _, ln := range tlsListeners {
			_ = ln.Close()
		}
	})

	localPort := tunnelTestLocalPort(t)
	accessPoints := []map[string]string{
		{"host": "ap1.example", "dialAddr": "127.0.0.1", "region": "r", "spkiSha256": spkiSHA256HexFromTLSCert(t, cert1)},
		{"host": "ap2.example", "dialAddr": "127.0.0.2", "region": "r", "spkiSha256": spkiSHA256HexFromTLSCert(t, cert2)},
		{"host": "ap3.example", "dialAddr": "127.0.0.3", "region": "r", "spkiSha256": spkiSHA256HexFromTLSCert(t, cert3)},
		{"host": "ap4.example", "dialAddr": "127.0.0.4", "region": "r", "spkiSha256": spkiSHA256HexFromTLSCert(t, cert4)},
	}
	body, err := json.Marshal(map[string]any{
		"code":          150,
		"rules":         []map[string]any{{"id": "a", "localPort": localPort, "nodePort": sharedPort}},
		"accessPoints":  accessPoints,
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
	if tunnelSnap == nil || len(tunnelSnap.candidates) != 4 {
		t.Fatalf("candidate count = %d, want 4", len(tunnelSnap.candidates))
	}

	for _, ln := range tlsListeners {
		_ = ln.Close()
	}
	releaseTCPListenPortOnHosts(t, sharedPort, hosts...)

	plainListeners := []net.Listener{
		startPlainNodeStub(t, net.JoinHostPort(hosts[0], portStr)),
		startPlainNodeStub(t, net.JoinHostPort(hosts[1], portStr)),
		startPlainNodeStub(t, net.JoinHostPort(hosts[2], portStr)),
		startPlainNodeStub(t, net.JoinHostPort(hosts[3], portStr)),
	}
	t.Cleanup(func() {
		for _, ln := range plainListeners {
			_ = ln.Close()
		}
	})

	local := dialLoopbackTLS(t, localPort)
	pingAt := time.Now()
	if _, err := local.Write([]byte("ping\n")); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	_ = local.SetReadDeadline(time.Now().Add(8 * time.Second))
	_, readErr := local.Read(make([]byte, 64))
	elapsed := time.Since(pingAt)

	t.Run("closesWithin6sOfPing", func(t *testing.T) {
		if elapsed > 6*time.Second {
			t.Fatalf("local connection stayed open for %v after ping, want close within 6s", elapsed)
		}
		if readErr == nil {
			t.Fatal("expected local connection to close after exhausting relay budget")
		}
	})
	t.Run("stateStill150", func(t *testing.T) {
		if got := State(); got != 150 {
			t.Fatalf("State = %d, want 150", got)
		}
	})
}
