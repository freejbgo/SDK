package ca

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

func WriteInstanceClientCA(base string, instanceID uuid.UUID) error {
	if err := EnsureInstancesDir(base); err != nil {
		return err
	}
	id := strings.ToLower(instanceID.String())
	keyPath := InstanceKeyPath(base, id)
	certPath := InstanceCertPath(base, id)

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
			CommonName: id,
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

	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
		_ = os.Remove(keyPath)
		return err
	}
	return nil
}

func RemoveInstanceClientCA(base string, instanceID uuid.UUID) error {
	id := strings.ToLower(instanceID.String())
	keyPath := InstanceKeyPath(base, id)
	certPath := InstanceCertPath(base, id)
	var firstErr error
	if err := os.Remove(keyPath); err != nil && !os.IsNotExist(err) {
		firstErr = err
	}
	if err := os.Remove(certPath); err != nil && !os.IsNotExist(err) && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

func InstanceIDString(instanceID uuid.UUID) string {
	return strings.ToLower(instanceID.String())
}

// InstanceCAExists reports whether both key and cert files exist for the instance.
func InstanceCAExists(base string, instanceID uuid.UUID) bool {
	id := InstanceIDString(instanceID)
	if _, err := os.Stat(InstanceKeyPath(base, id)); err != nil {
		return false
	}
	if _, err := os.Stat(InstanceCertPath(base, id)); err != nil {
		return false
	}
	return true
}

// ParseInstanceID parses a UUID string for instance paths.
func ParseInstanceID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

// ErrMissingCADir is returned when CA_DIR is unset.
var ErrMissingCADir = fmt.Errorf("CA_DIR is required")
