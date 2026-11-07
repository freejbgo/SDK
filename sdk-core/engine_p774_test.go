//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestEmptyKeyWhileRunningP774(t *testing.T) {
	resetEngineGlobals(t)

	localPort := tunnelTestLocalPort(t)
	body := fmt.Sprintf(`{"code":150,"rules":[{"id":"a","localPort":%d,"nodePort":%d}],"accessPoints":[{"host":"n.example","dialAddr":"203.0.113.10","region":"r","spkiSha256":"ab"}]}`, localPort, bootstrapStubNodePort)

	var bootstrapPosts int32
	cert, caPEM, err := shieldExampleCert()
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	stubLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = stubLn.Close() })
	stubAddr := stubLn.Addr().String()
	stub := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&bootstrapPosts, 1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		}),
	}
	go func() { _ = stub.Serve(stubLn) }()

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	setBootstrapRoundTripperForTest(&http.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs:    pool,
			ServerName: "shield.example",
		},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	})

	setSessionURLForTest("https://shield.example/v1/session")

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("first Init = %d, want 150", got)
	}
	if State() != 150 {
		t.Fatalf("State = %d, want 150", State())
	}

	postsBefore := atomic.LoadInt32(&bootstrapPosts)
	if got := Init("550e8400-e29b-41d4-a716-446655440000", ""); got != 170 {
		t.Fatalf("empty key Init = %d, want 170", got)
	}
	if State() != 150 {
		t.Fatalf("State after empty key = %d, want 150", State())
	}
	if atomic.LoadInt32(&bootstrapPosts) != postsBefore {
		t.Fatal("empty key must not send bootstrap HTTP")
	}
	conn := dialLoopbackTLS(t, localPort)
	_ = conn.Close()
	if LocalPort(0) != localPort {
		t.Fatalf("LocalPort(0) = %d, want %d", LocalPort(0), localPort)
	}
}
