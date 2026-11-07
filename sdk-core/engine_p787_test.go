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

func TestInitRejectsTwoPrivateKeySegmentsP787(t *testing.T) {
	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)
	doubleKey := string(clientKeyPEM) + string(clientKeyPEM)

	localPort := tunnelTestLocalPort(t)
	body, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": bootstrapStubNodePort},
		},
		"accessPoints": []map[string]string{
			{"host": "node-a.example", "dialAddr": "127.0.0.1", "region": "r", "spkiSha256": "ab"},
		},
		"clientCertPem": string(clientCertPEM),
		"clientKeyPem":  doubleKey,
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

func runBootstrapStub(t *testing.T, body []byte) {
	t.Helper()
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
	go func() {
		stub := &http.Server{
			ReadHeaderTimeout: 10 * time.Second,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(body)
			}),
		}
		_ = stub.Serve(stubLn)
	}()

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	setBootstrapRoundTripperForTest(&http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "shield.example"},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	})
	setSessionURLForTest("https://shield.example/v1/session")
}
