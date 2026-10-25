package ca_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"shield/control/internal/ca"
)

func TestServerCAContent(t *testing.T) {
	base := t.TempDir()
	if err := ca.EnsureServerCAOnStartup(base); err != nil {
		t.Fatalf("startup: %v", err)
	}
	pemBytes, err := os.ReadFile(filepath.Join(base, "ca.crt"))
	if err != nil {
		t.Fatalf("read cert: %v", err)
	}
	block, _ := pem.Decode(pemBytes)
	if block == nil || block.Type != "CERTIFICATE" {
		t.Fatal("expected PEM CERTIFICATE block")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}

	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Fatalf("public key is %T, want *ecdsa.PublicKey", cert.PublicKey)
	}
	if pub.Curve != elliptic.P256() {
		t.Fatalf("curve is %v, want P-256", pub.Curve)
	}
	if !cert.IsCA {
		t.Fatal("IsCA is false, want true")
	}
	if !cert.BasicConstraintsValid {
		t.Fatal("BasicConstraintsValid is false")
	}
	if cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		t.Fatal("KeyUsage missing Certificate Sign")
	}
	if cert.KeyUsage&x509.KeyUsageCRLSign == 0 {
		t.Fatal("KeyUsage missing CRL Sign")
	}
}
