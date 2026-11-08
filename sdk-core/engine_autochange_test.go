//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestBindAutoChangeOnConflictP902(t *testing.T) {
	resetEngineGlobals(t)
	SetAutoChangeLocalPort(true)
	t.Cleanup(func() { SetAutoChangeLocalPort(false) })

	conflictPort := mustFreeTCPPortOn(t, "127.0.0.1")
	hold, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(conflictPort)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = hold.Close() })

	body := fmt.Sprintf(`{"code":150,"rules":[{"id":"a","localPort":%d,"nodePort":%d}],"accessPoints":[{"host":"n.example","dialAddr":"203.0.113.10","region":"r","spkiSha256":"ab"}]}`, conflictPort, bootstrapStubNodePort)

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
	SetSessionURLForTest(t, "https://shield.example/v1/session")

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init=%d want 150", got)
	}
	t.Cleanup(func() {
		Stop()
	})

	actual := ResolveListenPort("127.0.0.1", conflictPort)
	if actual == conflictPort || actual <= 0 {
		t.Fatalf("ResolveListenPort(%d)=%d want alternate", conflictPort, actual)
	}
	if got := LocalPort(0); got != actual {
		t.Fatalf("LocalPort(0)=%d ResolveListenPort=%d", got, actual)
	}
	waitLoopbackTCPReadyOn(t, "127.0.0.1", actual, 3*time.Second)
}

func TestBindFailureWithoutAutoChangeP773Still(t *testing.T) {
	SetAutoChangeLocalPort(false)
	TestBindFailureClosesPortsP773(t)
}
