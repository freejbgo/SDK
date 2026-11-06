package agent_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/apipassword"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestOtherInstanceCertRejected(t *testing.T) {
	const (
		instanceA = "00000000-0000-4000-8000-000000000001"
		instanceB = "00000000-0000-4000-8000-000000000002"
		listenPt  = 27001
	)
	ruleName := "rule-" + instanceA

	caPEM, clientCertA := generateInstanceClientCert(t, instanceA)
	_, clientCertB := generateInstanceClientCert(t, instanceB)

	originLn, err := net.Listen("tcp", "127.0.0.1:37000")
	if err != nil {
		t.Fatalf("origin: %v", err)
	}
	defer originLn.Close()
	var originMu sync.Mutex
	originHits := 0
	go acceptPingCountOrigin(t, originLn, &originMu, &originHits)

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	caDir := filepath.Join(dir, "client-ca")
	if err := os.MkdirAll(caDir, 0o755); err != nil {
		t.Fatal(err)
	}
	serverCertPath, serverKeyPath := writeServerTLSFiles(t, dir)

	t.Setenv("SHIELD_CLIENT_CA_DIR", caDir)
	t.Setenv("SHIELD_SERVER_CERT", serverCertPath)
	t.Setenv("SHIELD_SERVER_KEY", serverKeyPath)

	respBody, _ := json.Marshal(map[string]any{
		"configEpoch": 1,
		"services": []map[string]any{
			{
				"name": ruleName, "listenPort": listenPt, "originHost": "127.0.0.1", "originPort": 37000,
				"instanceId": instanceA, "clientCaPem": caPEM,
			},
		},
	})
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(freePort(t)))
	t.Setenv("SHIELD_FAKE_GOST_API", "1")
	configureFakeGostAPI(t)

	apipassword.SetGenerateForTest(func() (string, error) { return "0123456789abcdef0123456789abcdef", nil })
	t.Cleanup(func() { apipassword.SetGenerateForTest(nil) })

	stop := make(chan struct{})
	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config: nodeconfig.File{
				ControlURL: stub.URL,
				NodeID:     instanceA,
				SecretFile: secretPath,
			},
			GostBin:           fakeGost,
			WorkDir:           dir,
			Shutdown:          stop,
			HeartbeatInterval: 200 * time.Millisecond,
		})
	}()

	addr := net.JoinHostPort("127.0.0.1", itoa(listenPt))
	deadline := time.Now().Add(15 * time.Second)
	for {
		if tryTLSPingPong(t, addr, clientCertA) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timeout waiting for aligned TLS service with instance A client cert")
		}
		time.Sleep(50 * time.Millisecond)
	}

	originMu.Lock()
	hitsAfterGood := originHits
	originMu.Unlock()
	if hitsAfterGood < 1 {
		t.Fatalf("origin hits after good cert: %d want >= 1", hitsAfterGood)
	}

	conn, err := tlsDialWithClientCert(addr, clientCertB)
	if err == nil {
		_, _ = conn.Write([]byte("ping\n"))
		conn.Close()
	}
	originMu.Lock()
	hitsAfterBad := originHits
	originMu.Unlock()
	if hitsAfterBad != hitsAfterGood {
		t.Fatalf("origin hits increased after other-instance cert: before=%d after=%d", hitsAfterGood, hitsAfterBad)
	}

	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for agent shutdown")
	}
}

func generateInstanceClientCert(t *testing.T, instanceID string) (caPEM string, client tls.Certificate) {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("ca key: %v", err)
	}
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: instanceID},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create ca cert: %v", err)
	}
	caPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}))

	clientKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("client key: %v", err)
	}
	clientTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: instanceID},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	clientDER, err := x509.CreateCertificate(rand.Reader, clientTemplate, caTemplate, &clientKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create client cert: %v", err)
	}
	clientCertPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: clientDER})
	clientKeyPEM, err := x509.MarshalPKCS8PrivateKey(clientKey)
	if err != nil {
		t.Fatalf("marshal client key: %v", err)
	}
	clientKeyBlock := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: clientKeyPEM})
	client, err = tls.X509KeyPair(clientCertPEM, clientKeyBlock)
	if err != nil {
		t.Fatalf("client key pair: %v", err)
	}
	return caPEM, client
}

func writeServerTLSFiles(t *testing.T, dir string) (certPath, keyPath string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("server key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "node.test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("server cert: %v", err)
	}
	certPath = filepath.Join(dir, "server.crt")
	keyPath = filepath.Join(dir, "server.key")
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	return certPath, keyPath
}

func tlsDialWithClientCert(addr string, cert tls.Certificate) (net.Conn, error) {
	return tls.Dial("tcp", addr, &tls.Config{
		Certificates:       []tls.Certificate{cert},
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS12,
	})
}

func tryTLSPingPong(t *testing.T, addr string, cert tls.Certificate) bool {
	t.Helper()
	conn, err := tlsDialWithClientCert(addr, cert)
	if err != nil {
		return false
	}
	defer conn.Close()
	if _, err := conn.Write([]byte("ping\n")); err != nil {
		return false
	}
	buf := make([]byte, 8)
	n, err := io.ReadFull(conn, buf[:5])
	return err == nil && string(buf[:n]) == "pong\n"
}

func acceptPingCountOrigin(t *testing.T, ln net.Listener, mu *sync.Mutex, count *int) {
	t.Helper()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			buf := make([]byte, 8)
			n, err := io.ReadFull(c, buf[:5])
			if err != nil || string(buf[:n]) != "ping\n" {
				return
			}
			mu.Lock()
			*count++
			mu.Unlock()
			_, _ = c.Write([]byte("pong\n"))
		}(conn)
	}
}
