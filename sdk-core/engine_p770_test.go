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
	ports := distinctTunnelTestLocalPorts(t, 2)
	lpOld, lpNew := ports[0], ports[1]
	body := fmt.Sprintf(`{"code":150,"rules":[`+
		`{"id":"550e8400-e29b-41d4-a716-446655440001","localPort":%d,"nodePort":%d},`+
		`{"id":"550e8400-e29b-41d4-a716-446655440002","localPort":%d,"nodePort":%d}`+
		`],"accessPoints":[{"host":"n.example","dialAddr":"203.0.113.10","region":"r","spkiSha256":"ab"}]}`, lpNew, bootstrapStubNodePort2, lpOld, bootstrapStubNodePort)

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
		t.Fatalf("Init = %d, want 150", got)
	}
	if LocalPort(0) != lpOld {
		t.Fatalf("LocalPort(0) = %d, want %d (older rule)", LocalPort(0), lpOld)
	}
	if LocalPort(1) != lpNew {
		t.Fatalf("LocalPort(1) = %d, want %d", LocalPort(1), lpNew)
	}
}
