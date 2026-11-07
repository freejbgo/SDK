// Package servercert reports the node TLS certificate SPKI fingerprint for heartbeats.
package servercert

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
)

// SPKISha256FromFile reads a PEM certificate and returns the SPKI SHA-256 fingerprint (§10).
func SPKISha256FromFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return "", fmt.Errorf("no PEM block in %s", path)
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return "", err
	}
	pubDER, err := x509.MarshalPKIXPublicKey(cert.PublicKey)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(pubDER)
	return hex.EncodeToString(sum[:]), nil
}
