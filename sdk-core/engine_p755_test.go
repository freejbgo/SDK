//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestBootstrapUntrustedTLSP755(t *testing.T) {
	resetEngineGlobals(t)

	var posts int32
	cert, _, err := shieldExampleCert()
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
			atomic.StoreInt32(&posts, 1)
			http.NotFound(w, r)
		}),
	}
	go func() { _ = stub.Serve(stubLn) }()

	setBootstrapDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
	})

	setSessionURLForTest("https://shield.example/v1/session")

	got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
	if got != 0 {
		t.Fatalf("Init = %d, want 0", got)
	}
	if State() != 0 {
		t.Fatalf("State = %d, want 0", State())
	}
	if atomic.LoadInt32(&posts) != 0 {
		t.Fatal("stub must not receive bootstrap HTTP when TLS trust fails")
	}
}
