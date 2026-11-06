//go:build linux

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestInitLateBindAfterSlowProbeP804(t *testing.T) {
	fastBind, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Skipf("127.0.0.2 not available: %v", err)
	}
	_ = fastBind.Close()

	resetEngineGlobals(t)

	caCert, caKey, serverCAPEM := mustTunnelCA(t)
	fastCert := mustTunnelServerCert(t, caCert, caKey, "fast.example")
	slowCert := mustTunnelServerCert(t, caCert, caKey, "slow.example")
	_, clientCertPEM, clientKeyPEM := mustTunnelClientCert(t, caCert, caKey)

	sharedPort := mustSharedListenPort(t, "127.0.0.1", "127.0.0.2")
	portStr := strconv.Itoa(sharedPort)
	fastLn, err := tls.Listen("tcp", net.JoinHostPort("127.0.0.1", portStr), &tls.Config{Certificates: []tls.Certificate{fastCert}})
	if err != nil {
		t.Fatalf("fast listen: %v", err)
	}
	t.Cleanup(func() { _ = fastLn.Close() })
	go func() {
		for {
			c, err := fastLn.Accept()
			if err != nil {
				return
			}
			go func(client net.Conn) {
				_, _ = io.Copy(io.Discard, client)
				_ = client.Close()
			}(c)
		}
	}()

	var slowTCPAccepted atomic.Bool
	var slowTLSCompleted atomic.Bool
	slowLn, err := net.Listen("tcp", net.JoinHostPort("127.0.0.2", portStr))
	if err != nil {
		t.Fatalf("slow listen: %v", err)
	}
	t.Cleanup(func() { _ = slowLn.Close() })
	go func() {
		for {
			raw, err := slowLn.Accept()
			if err != nil {
				return
			}
			slowTCPAccepted.Store(true)
			go func(c net.Conn) {
				time.Sleep(30 * time.Second)
				srv := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{slowCert}})
				if srv.Handshake() == nil {
					slowTLSCompleted.Store(true)
				}
				_ = srv.Close()
			}(raw)
		}
	}()

	spkiFast := spkiSHA256HexFromTLSCert(t, fastCert)
	spkiSlow := spkiSHA256HexFromTLSCert(t, slowCert)
	localPort := tunnelTestLocalPort(t)
	bootstrapBody, err := json.Marshal(map[string]any{
		"code": 150,
		"rules": []map[string]any{
			{"id": "a", "localPort": localPort, "nodePort": sharedPort},
		},
		"accessPoints": []map[string]string{
			{"host": "fast.example", "dialAddr": "127.0.0.1", "region": "f", "spkiSha256": spkiFast},
			{"host": "slow.example", "dialAddr": "127.0.0.2", "region": "s", "spkiSha256": spkiSlow},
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
			time.Sleep(6 * time.Second)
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

	initStart := time.Now()
	got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")

	t.Run("fastProbeSucceeded", func(t *testing.T) {
		if got != 150 {
			t.Fatalf("Init = %d, want 150", got)
		}
		if tunnelSnap == nil || tunnelSnap.accessPoint.Host != "fast.example" {
			host := ""
			if tunnelSnap != nil {
				host = tunnelSnap.accessPoint.Host
			}
			t.Fatalf("selected host = %q, want fast.example", host)
		}
	})
	t.Run("slowProbeHungTCPOnly", func(t *testing.T) {
		deadline := time.Now().Add(3 * time.Second)
		for !slowTCPAccepted.Load() && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if !slowTCPAccepted.Load() {
			t.Fatal("slow access point never accepted TCP")
		}
		if slowTLSCompleted.Load() {
			t.Fatal("slow access point completed TLS")
		}
	})
	t.Run("state150AtNineSeconds", func(t *testing.T) {
		wait := time.Until(initStart.Add(9 * time.Second))
		if wait > 0 {
			time.Sleep(wait)
		}
		if got := State(); got != 150 {
			t.Fatalf("State = %d, want 150 at 9s after Init", got)
		}
		conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(localPort)))
		if err != nil {
			t.Fatalf("local dial: %v", err)
		}
		_ = conn.Close()
	})
}
