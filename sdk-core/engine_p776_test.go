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
	"shield/testwait"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestReinitClosesActiveTLSConnP776(t *testing.T) {
	resetEngineGlobals(t)

	localPort := tunnelTestLocalPort(t)

	body := fmt.Sprintf(`{"code":150,"rules":[{"id":"a","localPort":%d,"nodePort":%d}],"accessPoints":[{"host":"n.example","dialAddr":"203.0.113.10","region":"r","spkiSha256":"ab"}]}`, localPort, bootstrapStubNodePort)

	hang := make(chan struct{})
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
			if atomic.AddInt32(&posts, 1) > 1 {
				<-hang
			}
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

	client, err := tls.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(localPort)), &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatalf("tls dial: %v", err)
	}

	done := make(chan struct{})
	go func() {
		_ = Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
		close(done)
	}()

	testwait.PollUntil(t, 3*time.Second, "second bootstrap POST", func() bool {
		return atomic.LoadInt32(&posts) >= 2
	})
	var sawEOF bool
	testwait.PollUntil(t, 5*time.Second, "active TLS EOF during second Init", func() bool {
		buf := make([]byte, 1)
		_ = client.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		_, err := client.Read(buf)
		if err == io.EOF {
			sawEOF = true
			return true
		}
		if err != nil {
			return true
		}
		return false
	})
	close(hang)
	if !sawEOF {
		<-done
		_ = client.Close()
		return
	}
	waitSignal(t, done, 10*time.Second, "second Init did not finish")
	_ = client.Close()
}
