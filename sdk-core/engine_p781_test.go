//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestStopClosesActiveTLSConnP781(t *testing.T) {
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
	setSessionURLForTest("https://shield.example/v1/session")

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 150 {
		t.Fatalf("Init = %d, want 150", got)
	}

	client, err := tls.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(localPort)), &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatalf("tls dial: %v", err)
	}

	stopDone := make(chan struct{})
	go func() {
		_ = Stop()
		close(stopDone)
	}()
	<-stopDone

	buf := make([]byte, 1)
	_, err = client.Read(buf)
	if err == nil {
		t.Fatal("expected read error after Stop")
	}
	if err != io.EOF && !isConnClosed(err) {
		t.Fatalf("Read = %v, want EOF or closed", err)
	}
	_ = client.Close()
}

func isConnClosed(err error) bool {
	if err == nil {
		return false
	}
	if op, ok := err.(*net.OpError); ok {
		return op.Err != nil
	}
	return true
}
