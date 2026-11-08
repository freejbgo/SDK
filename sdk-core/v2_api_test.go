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

func TestResolveListenPortIdle(t *testing.T) {
	if got := ResolveListenPort("127.0.0.1", 10001); got != 0 {
		t.Fatalf("idle state want 0 got %d", got)
	}
}

func TestResolveListenPortAfterListen(t *testing.T) {
	resetEngineGlobals(t)

	localPort := tunnelTestLocalPort(t)
	body := fmt.Sprintf(`{"code":150,"rules":[{"id":"a","localPort":%d,"nodePort":%d}],"accessPoints":[{"host":"n.example","dialAddr":"203.0.113.10","region":"r","spkiSha256":"ab"}]}`, localPort, bootstrapStubNodePort)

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
		t.Fatalf("Init=%d", got)
	}
	t.Cleanup(func() {
		Stop()
		releaseTCPListenPort(t, localPort)
	})

	if got := ResolveListenPort("127.0.0.1", localPort); got != localPort {
		t.Fatalf("ResolveListenPort=%d want %d", got, localPort)
	}
	// 金盾：127.* 规则 IP；本机仍只监听 127.0.0.1
	if got := ResolveListenPort("127.0.10.21", localPort); got != localPort {
		t.Fatalf("127.* rule ip pass-through=%d want %d", got, localPort)
	}
	// 金盾：无映射冲突时原样返回请求端口
	other := localPort + 1
	if got := ResolveListenPort("127.0.0.1", other); got != other {
		t.Fatalf("pass-through port=%d want %d", got, other)
	}
	if got := ResolveListenPort("10.0.0.1", localPort); got != 0 {
		t.Fatalf("non-loopback want 0 got %d", got)
	}
}

func TestClinkInitEmptyInstanceID(t *testing.T) {
	resetEngineGlobals(t)
	old := InstanceID
	InstanceID = ""
	t.Cleanup(func() { InstanceID = old })
	if got := ClinkInit("sk-test"); got != 2 {
		t.Fatalf("ClinkInit empty InstanceID=%d want 2", got)
	}
	if State() != 0 {
		t.Fatalf("ClinkInit empty InstanceID must not change State, got %d", State())
	}
}

func TestSetAutoChangeLocalPort(t *testing.T) {
	SetAutoChangeLocalPort(true)
	t.Cleanup(func() { SetAutoChangeLocalPort(false) })
	if !AutoChangeLocalPort() {
		t.Fatal("expected enabled")
	}
	SetAutoChangeLocalPort(false)
	if AutoChangeLocalPort() {
		t.Fatal("expected disabled")
	}
}
