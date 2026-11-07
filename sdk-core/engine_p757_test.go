//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBootstrapJSONContentTypeReturns150P757(t *testing.T) {
	resetEngineGlobals(t)

	localPort := tunnelTestLocalPort(t)
	var posts int32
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
			if r.Method != http.MethodPost || r.URL.Path != "/v1/session" {
				http.NotFound(w, r)
				return
			}
			ct := r.Header.Get("Content-Type")
			base := strings.TrimSpace(strings.Split(ct, ";")[0])
			if base != "application/json" {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"code":0}`))
				return
			}
			atomic.StoreInt32(&posts, 1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(fmt.Sprintf(`{"code":150,"rules":[{"id":"a","localPort":%d,"nodePort":%d}],"accessPoints":[{"host":"n.example","dialAddr":"203.0.113.10","region":"r","spkiSha256":"ab"}]}`, localPort, bootstrapStubNodePort)))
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

	got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
	if got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}
	if State() != 150 {
		t.Fatalf("State = %d, want 150", State())
	}
	if LocalPort(0) != localPort {
		t.Fatalf("LocalPort(0) = %d, want %d", LocalPort(0), localPort)
	}
	if atomic.LoadInt32(&posts) != 1 {
		t.Fatal("expected bootstrap POST with application/json")
	}
}
