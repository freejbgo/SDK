package ca

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

// EnsureServerCAOnStartup prepares CA_DIR for the server root CA per section 7.
func EnsureServerCAOnStartup(base string) error {
	if err := os.MkdirAll(base, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(base, 0o700); err != nil {
		return err
	}
	if err := EnsureInstancesDir(base); err != nil {
		return err
	}
	if err := os.Chmod(InstancesDir(base), 0o700); err != nil {
		return err
	}

	keyPath := serverCAKeyPath(base)
	if _, err := os.Stat(keyPath); err == nil {
		return ensureServerCAFilePermissions(base)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName: "shield-server-ca",
		},
		NotBefore:             now.Add(-120 * time.Second),
		NotAfter:              now.AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return err
	}

	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})

	certPath := serverCACertPath(base)
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
		_ = os.Remove(keyPath)
		return err
	}
	return ensureServerCAFilePermissions(base)
}

func serverCAKeyPath(base string) string {
	return filepath.Join(base, "ca.key")
}

func serverCACertPath(base string) string {
	return filepath.Join(base, "ca.crt")
}

func ensureServerCAFilePermissions(base string) error {
	if err := os.Chmod(serverCAKeyPath(base), 0o600); err != nil {
		return err
	}
	return os.Chmod(serverCACertPath(base), 0o644)
}
