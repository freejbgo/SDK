//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func startBootstrapStubP962(t *testing.T, onPost func(body []byte)) (cleanup func()) {
	t.Helper()
	cert, caPEM, err := shieldExampleCert()
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	stubLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	stubAddr := stubLn.Addr().String()
	stub := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/v1/session" {
				http.NotFound(w, r)
				return
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read body: %v", err)
				return
			}
			if onPost != nil {
				onPost(body)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":0}`))
		}),
	}
	go func() { _ = stub.Serve(stubLn) }()
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	setBootstrapRoundTripperForTest(&http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "shield.example"},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	})
	setSessionURLForTest("https://shield.example/v1/session")
	return func() { _ = stubLn.Close() }
}

func TestInitBootstrapBodyIncludesDeviceIDP962(t *testing.T) {
	resetEngineGlobals(t)
	if err := SetDeviceID("client-slot-a"); err != nil {
		t.Fatal(err)
	}
	var posts int32
	var lastBody []byte
	cleanup := startBootstrapStubP962(t, func(body []byte) {
		lastBody = append([]byte(nil), body...)
		atomic.StoreInt32(&posts, 1)
	})
	defer cleanup()

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 0 {
		t.Fatalf("Init = %d", got)
	}
	if atomic.LoadInt32(&posts) != 1 {
		t.Fatal("no bootstrap post")
	}
	var parsed map[string]string
	if err := json.Unmarshal(lastBody, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed["deviceId"] != "client-slot-a" {
		t.Fatalf("deviceId %q", parsed["deviceId"])
	}
}

func TestInitInvalidDeviceIDReturns170P962(t *testing.T) {
	resetEngineGlobals(t)
	t.Setenv("SHIELD_DEVICE_ID", "not valid")
	var posts int32
	cleanup := startBootstrapStubP962(t, func(body []byte) {
		atomic.StoreInt32(&posts, 1)
	})
	defer cleanup()

	got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91")
	if got != 170 {
		t.Fatalf("Init = %d want 170", got)
	}
	if atomic.LoadInt32(&posts) != 0 {
		t.Fatal("should not POST")
	}
}