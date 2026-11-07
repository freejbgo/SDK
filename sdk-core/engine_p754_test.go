//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"shield/testwait"
	"sync/atomic"
	"testing"
	"time"
)

func TestBootstrapPostIgnoresProxyEnvP754(t *testing.T) {
	resetEngineGlobals(t)
	// P754 / P623 pattern: junk proxy env must not block bootstrap reaching the stub.
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:9")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:9")

	cert, caPEM, err := shieldExampleCert()
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	var posts int32
	stubLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("stub listen: %v", err)
	}
	t.Cleanup(func() { _ = stubLn.Close() })
	stub := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost && r.URL.Path == "/v1/session" {
				atomic.StoreInt32(&posts, 1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"code":0}`))
				return
			}
			http.NotFound(w, r)
		}),
	}
	go func() { _ = stub.Serve(stubLn) }()

	stubAddr := stubLn.Addr().String()
	setBootstrapDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
	})

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	setBootstrapRoundTripperForTest(&http.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs:    pool,
			ServerName: "shield.example",
		},
	})

	setSessionURLForTest("https://shield.example/v1/session")

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 0 {
		t.Fatalf("Init = %d, want 0", got)
	}
	testwait.PollUntil(t, 2*time.Second, "bootstrap POST with proxy env set", func() bool {
		return atomic.LoadInt32(&posts) >= 1
	})
	if atomic.LoadInt32(&posts) != 1 {
		t.Fatal("stub did not receive bootstrap POST")
	}
}

func TestBootstrapTransportIgnoresProxyEnvP754(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:9")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:9")

	req, err := http.NewRequest(http.MethodPost, "https://shield.example/v1/session", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	tr, ok := bootstrapTransport().(*http.Transport)
	if !ok {
		t.Fatalf("bootstrap transport type %T", bootstrapTransport())
	}
	u, err := tr.Proxy(req)
	if err != nil {
		t.Fatalf("proxy: %v", err)
	}
	if u != nil {
		t.Fatalf("proxy = %v, want nil", u)
	}
}
