//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestLocalPortZeroOldestRuleP770(t *testing.T) {
	resetEngineGlobals(t)

	// Later-created rule has smaller id; LocalPort(0) is the older rule's port.
	body := fmt.Sprintf(`{"code":150,"rules":[`+
		`{"id":"550e8400-e29b-41d4-a716-446655440001","localPort":10001,"nodePort":%d},`+
		`{"id":"550e8400-e29b-41d4-a716-446655440002","localPort":10000,"nodePort":%d}`+
		`],"accessPoints":[{"host":"n.example","dialAddr":"203.0.113.10","region":"r","spkiSha256":"ab"}]}`, bootstrapStubNodePort2, bootstrapStubNodePort)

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
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(body))
		}),
	}
	go func() { _ = stub.Serve(stubLn) }()

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	bootstrapRoundTripper = &http.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs:    pool,
			ServerName: "shield.example",
		},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	}

	SessionURL = "https://shield.example/v1/session"

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}
	if LocalPort(0) != 10000 {
		t.Fatalf("LocalPort(0) = %d, want 10000 (older rule)", LocalPort(0))
	}
	if LocalPort(1) != 10001 {
		t.Fatalf("LocalPort(1) = %d, want 10001", LocalPort(1))
	}
}
