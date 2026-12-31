package heartbeat_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/nodesecret"
	"shield/node-agent/internal/servercert"
)

func TestBuildInitialBodyRespectsShieldServerCertEnv(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "server.crt")
	writeServerCertP626(t, certPath)

	want, err := servercert.SPKISha256FromFile(certPath)
	if err != nil {
		t.Fatalf("expected spki: %v", err)
	}

	t.Setenv("SHIELD_SERVER_CERT", certPath)
	t.Cleanup(func() { t.Setenv("SHIELD_SERVER_CERT", "") })
	heartbeat.SetServerCertPathForTest("")
	t.Cleanup(func() { heartbeat.SetServerCertPathForTest("") })

	raw, err := heartbeat.BuildInitialBody()
	if err != nil {
		t.Fatalf("BuildInitialBody: %v", err)
	}
	p, err := heartbeat.ParseInitialPayload(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if p.SpkiSha256 != want {
		t.Fatalf("spkiSha256: %q want %q", p.SpkiSha256, want)
	}
}

func TestFirstHeartbeatIncludesSPKIWhenServerCertExistsP626(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "server.crt")
	writeServerCertP626(t, certPath)

	want, err := servercert.SPKISha256FromFile(certPath)
	if err != nil {
		t.Fatalf("expected spki: %v", err)
	}

	heartbeat.SetServerCertPathForTest(certPath)
	t.Cleanup(func() { heartbeat.SetServerCertPathForTest("") })

	raw, err := heartbeat.BuildInitialBody()
	if err != nil {
		t.Fatalf("BuildInitialBody: %v", err)
	}
	p, err := heartbeat.ParseInitialPayload(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if p.SpkiSha256 != want {
		t.Fatalf("spkiSha256: %q want %q", p.SpkiSha256, want)
	}
	if len(p.SpkiSha256) != 64 {
		t.Fatalf("spki length: %d", len(p.SpkiSha256))
	}

	var gotBody []byte
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotBody = body
		w.WriteHeader(http.StatusOK)
	}))
	defer stub.Close()

	status, _, err := heartbeat.Post(context.Background(), stub.URL+"/v1/node/heartbeat", nodesecret.ValidTestSecret(), raw)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("status: %d", status)
	}
	p2, err := heartbeat.ParseInitialPayload(gotBody)
	if err != nil {
		t.Fatalf("stub parse: %v", err)
	}
	if p2.SpkiSha256 != want {
		t.Fatalf("stub spki: %q want %q", p2.SpkiSha256, want)
	}
}

func writeServerCertP626(t *testing.T, path string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "node.test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(path, pemBytes, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}
