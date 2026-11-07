package heartbeat_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"testing"
	"time"

	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/nodesecret"
	"shield/testwait"
)

func TestPostIgnoresProxyShieldExampleP623(t *testing.T) {
	// Transport.Proxy is pinned nil (see transport.go); env must not break shield.example POST.
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:9")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:9")

	received := make(chan struct{}, 1)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/node/heartbeat" {
			t.Errorf("path: %s", r.URL.Path)
		}
		select {
		case received <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusOK)
	})

	cert, err := shieldExampleCert()
	if err != nil {
		t.Fatalf("cert: %v", err)
	}
	pool, err := x509.SystemCertPool()
	if err != nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM(pemCertificate(cert)) {
		t.Fatal("append cert")
	}
	heartbeat.SetRootCAsForTest(pool)
	t.Cleanup(func() { heartbeat.SetRootCAsForTest(nil) })

	ln, err := tlsListenShieldExample(t, cert)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	stubSrv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() { _ = stubSrv.Serve(ln) }()

	stubAddr := ln.Addr().String()
	heartbeat.SetDialContextForTest(func(ctx context.Context, network, addr string) (net.Conn, error) {
		d := net.Dialer{}
		return d.DialContext(ctx, network, stubAddr)
	})
	t.Cleanup(func() { heartbeat.SetDialContextForTest(nil) })

	body, err := heartbeat.FirstBody()
	if err != nil {
		t.Fatalf("body: %v", err)
	}
	status, _, err := heartbeat.Post(context.Background(), "https://shield.example/v1/node/heartbeat", nodesecret.ValidTestSecret(), body)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("status: %d", status)
	}

	testwait.WaitForStarted(t, received, 2*time.Second, "stub did not receive heartbeat")
}

func tlsListenShieldExample(t *testing.T, cert tls.Certificate) (net.Listener, error) {
	t.Helper()
	return tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
}

func pemCertificate(cert tls.Certificate) []byte {
	if len(cert.Certificate) == 0 {
		return nil
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
}

func shieldExampleCert() (tls.Certificate, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "shield.example"},
		DNSNames:     []string{"shield.example"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	return tls.X509KeyPair(certPEM, keyPEM)
}
