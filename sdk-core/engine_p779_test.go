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

	"shield/testwait"
)

func TestStopWaitsForPendingBootstrapP779(t *testing.T) {
	resetEngineGlobals(t)

	localPort := tunnelTestLocalPort(t)

	body := fmt.Sprintf(`{"code":150,"rules":[{"id":"a","localPort":%d,"nodePort":%d}],"accessPoints":[{"host":"n.example","dialAddr":"203.0.113.10","region":"r","spkiSha256":"ab"}]}`, localPort, bootstrapStubNodePort)

	release := make(chan struct{})
	var handlerEntered int32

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
			atomic.StoreInt32(&handlerEntered, 1)
			<-release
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

	initDone := make(chan int, 1)
	go func() {
		initDone <- Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
	}()

	testwait.PollUntil(t, 3*time.Second, "pending bootstrap handler entered", func() bool {
		return atomic.LoadInt32(&handlerEntered) == 1
	})
	if atomic.LoadInt32(&handlerEntered) != 1 {
		close(release)
		<-initDone
		t.Fatal("bootstrap request did not reach stub")
	}

	stopDone := make(chan struct{})
	go func() {
		_ = Stop()
		close(stopDone)
	}()

	testwait.WaitSignalOrAfter(t, stopDone, 200*time.Millisecond, func() {
		close(release)
		<-initDone
		t.Fatal("Stop returned before bootstrap response")
	}, nil)

	close(release)

	waitSignal(t, stopDone, 5*time.Second, "Stop did not return after bootstrap completed")
	<-initDone
}
