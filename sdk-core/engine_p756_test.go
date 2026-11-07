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

func TestBootstrapSdkVersionDefaultP756(t *testing.T) {
	resetEngineGlobals(t)

	var posts int32
	var sdkVersion atomic.Value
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
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read body: %v", err)
				return
			}
			var req struct {
				SDKVersion string `json:"sdkVersion"`
			}
			if err := json.Unmarshal(body, &req); err != nil {
				t.Errorf("json: %v", err)
				return
			}
			sdkVersion.Store(req.SDKVersion)
			atomic.StoreInt32(&posts, 1)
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
		TLSClientConfig: &tls.Config{
			RootCAs:    pool,
			ServerName: "shield.example",
		},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, stubAddr)
		},
	})

	Version = ""
	setSessionURLForTest("https://shield.example/v1/session")

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 0 {
		t.Fatalf("Init = %d, want 0", got)
	}
	if atomic.LoadInt32(&posts) != 1 {
		t.Fatal("expected bootstrap POST")
	}
	gotVer, _ := sdkVersion.Load().(string)
	if gotVer != "0.0.0" {
		t.Fatalf("sdkVersion = %q, want 0.0.0", gotVer)
	}
}
