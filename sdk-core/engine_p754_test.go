//go:build !devhttp

package sdkcore

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/url"
	"shield/testwait"
	"sync/atomic"
	"testing"
	"time"
)

func TestBootstrapPostsViaHTTPProxyP754(t *testing.T) {
	resetEngineGlobals(t)

	cert, caPEM, err := shieldExampleCert()
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	var posts int32
	stubLn, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("stub listen: %v", err)
	}
	t.Cleanup(func() { _ = stubLn.Close() })
	stub := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost && r.URL.Path == "/v1/session" {
				atomic.StoreInt32(&posts, 1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"code":0}`))
				return
			}
			http.NotFound(w, r)
		}),
	}
	go func() { _ = stub.Serve(stubLn) }()

	proxyLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("proxy listen: %v", err)
	}
	t.Cleanup(func() { _ = proxyLn.Close() })
	proxyURL := "http://" + proxyLn.Addr().String()
	t.Setenv("HTTP_PROXY", proxyURL)
	t.Setenv("HTTPS_PROXY", proxyURL)
	proxyParsed, err := url.Parse(proxyURL)
	if err != nil {
		t.Fatalf("proxy url: %v", err)
	}

	stopProxy := serveCONNECTProxy(t, proxyLn, stubLn.Addr().String())
	t.Cleanup(stopProxy)

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA")
	}
	bootstrapRoundTripper = &http.Transport{
		Proxy: http.ProxyURL(proxyParsed),
		TLSClientConfig: &tls.Config{
			RootCAs:    pool,
			ServerName: "shield.example",
		},
	}

	SessionURL = "https://shield.example/v1/session"

	if got := Init("550e8400-e29b-41d4-a716-446655440000", "sk-test-91"); got != 0 {
		t.Fatalf("Init = %d, want 0", got)
	}
	testwait.PollUntil(t, 2*time.Second, "bootstrap POST via proxy", func() bool {
		return atomic.LoadInt32(&posts) >= 1
	})
	if atomic.LoadInt32(&posts) != 1 {
		t.Fatal("stub did not receive bootstrap POST via proxy")
	}
}

func serveCONNECTProxy(t *testing.T, ln net.Listener, backendAddr string) func() {
	t.Helper()
	srv := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodConnect {
				http.Error(w, "CONNECT only", http.StatusMethodNotAllowed)
				return
			}
			remote, err := net.Dial("tcp", backendAddr)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			hj, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "hijack unsupported", http.StatusInternalServerError)
				return
			}
			clientConn, bufrw, err := hj.Hijack()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			_, _ = bufrw.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
			_ = bufrw.Flush()
			go func() {
				_, _ = io.Copy(remote, clientConn)
				_ = remote.Close()
				_ = clientConn.Close()
			}()
			go func() {
				_, _ = io.Copy(clientConn, remote)
				_ = remote.Close()
				_ = clientConn.Close()
			}()
		}),
	}
	go func() { _ = srv.Serve(ln) }()
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}
