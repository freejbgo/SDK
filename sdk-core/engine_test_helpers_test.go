package sdkcore

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"strconv"
	"testing"
	"time"
)

func resetEngineGlobals(t *testing.T) {
	t.Helper()
	SessionURL = ""
	Version = ""
	bootstrapRoundTripper = nil
	bootstrapDialContext = nil
	tunnelDialContext = nil
	tunnelSnap = nil
	mu.Lock()
	for _, ln := range listeners {
		_ = ln.Close()
	}
	listeners = nil
	ruleLocalPorts = nil
	state = 0
	mu.Unlock()
	forwardMu.Lock()
	for _, c := range activeConns {
		_ = c.Close()
	}
	activeConns = nil
	forwardMu.Unlock()
	t.Cleanup(func() {
		SessionURL = ""
		Version = ""
		bootstrapRoundTripper = nil
		bootstrapDialContext = nil
		tunnelDialContext = nil
		tunnelSnap = nil
		mu.Lock()
		for _, ln := range listeners {
			_ = ln.Close()
		}
		listeners = nil
		ruleLocalPorts = nil
		state = 0
		mu.Unlock()
		forwardMu.Lock()
		for _, c := range activeConns {
			_ = c.Close()
		}
		activeConns = nil
		forwardMu.Unlock()
	})
}

func dialLoopbackTLS(t *testing.T, port int) net.Conn {
	t.Helper()
	time.Sleep(25 * time.Millisecond)
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := tls.DialWithDialer(&d, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), &tls.Config{
		InsecureSkipVerify: true,
	})
	if err != nil {
		t.Fatalf("tls dial 127.0.0.1:%d: %v", port, err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func shieldExampleCert() (tls.Certificate, []byte, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, nil, err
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
		return tls.Certificate{}, nil, err
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	certPEM := caPEM
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	return cert, caPEM, err
}
