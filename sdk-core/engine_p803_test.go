//go:build linux

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestInitCancelsProbeWhenBudgetExhaustedP803(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	nodeCert := mustTunnelServerCert(t, caCert, caKey, "node-a.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	var probeRaw net.Conn
	var probeTCPAt time.Time
	nodeProbeTCPConnected = func(c net.Conn) {
		probeRaw = c
		probeTCPAt = time.Now()
	}
	t.Cleanup(func() { nodeProbeTCPConnected = nil })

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
			connectedAt := time.Now()
			go func(c net.Conn) {
				time.Sleep(1500 * time.Millisecond)
				srv := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{nodeCert}})
				_ = srv.Handshake()
				_ = srv.Close()
				_ = connectedAt
			}(raw)
		}
	}()

	localPort := tunnelTestLocalPort(t)
	bootstrapBody, err := json.Marshal(map[string]any{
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

	cert, caPEM, err := shieldExampleCert()
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	stubLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("stub listen: %v", err)
	}
	t.Cleanup(func() { _ = stubLn.Close() })
	stubAddr := stubLn.Addr().String()
	stub := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(7 * time.Second)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(bootstrapBody)
		}),
	}
	go func() { _ = stub.Serve(stubLn) }()

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	bootstrapRoundTripper = &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "shield.example"},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	}
	SessionURL = "https://shield.example/v1/session"

	start := time.Now()
	got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
	elapsed := time.Since(start)

	t.Run("initCode", func(t *testing.T) {
		if got != 0 {
			t.Fatalf("Init = %d, want 0", got)
		}
	})
	t.Run("withinNineSeconds", func(t *testing.T) {
		if elapsed > 9*time.Second {
			t.Fatalf("Init took %v, want <= 9s", elapsed)
		}
	})
	t.Run("state", func(t *testing.T) {
		if got := State(); got != 0 {
			t.Fatalf("State = %d, want 0", got)
		}
	})
	t.Run("probeClosedAfter1200ms", func(t *testing.T) {
		if probeRaw == nil || probeTCPAt.IsZero() {
			t.Fatal("probe never opened TCP")
		}
		wait := time.Until(probeTCPAt.Add(1200 * time.Millisecond))
		if wait > 0 {
			time.Sleep(wait)
		}
		probeRaw.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		buf := make([]byte, 1)
		_, err := probeRaw.Read(buf)
		if err == nil {
			t.Fatal("probe TCP still readable 1.2s after connect")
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
