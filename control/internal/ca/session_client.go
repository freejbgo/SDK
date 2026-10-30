package ca

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"time"

	"github.com/google/uuid"
)

// IssueSessionClientCert signs a short-lived client certificate with the instance client CA.
func IssueSessionClientCert(base string, instanceID uuid.UUID, notBefore, notAfter time.Time) (certPEM, keyPEM []byte, serialHex string, err error) {
	id := InstanceIDString(instanceID)
	caKeyPEM, err := os.ReadFile(InstanceKeyPath(base, id))
	if err != nil {
		return nil, nil, "", err
	}
	caCertPEM, err := os.ReadFile(InstanceCertPath(base, id))
	if err != nil {
		return nil, nil, "", err
	}

	caKeyBlock, _ := pem.Decode(caKeyPEM)
	if caKeyBlock == nil {
		return nil, nil, "", errors.New("invalid instance ca key pem")
	}
	caKeyAny, err := x509.ParsePKCS8PrivateKey(caKeyBlock.Bytes)
	if err != nil {
		return nil, nil, "", err
	}
	caKey, ok := caKeyAny.(*ecdsa.PrivateKey)
	if !ok {
		return nil, nil, "", errors.New("instance ca key not ecdsa")
	}

	caCertBlock, _ := pem.Decode(caCertPEM)
	if caCertBlock == nil {
		return nil, nil, "", errors.New("invalid instance ca cert pem")
	}
	caCert, err := x509.ParseCertificate(caCertBlock.Bytes)
	if err != nil {
		return nil, nil, "", err
	}

	serialBytes := make([]byte, 16)
	if _, err := rand.Read(serialBytes); err != nil {
		return nil, nil, "", err
	}
	serialHex = hex.EncodeToString(serialBytes)
	serial := new(big.Int).SetBytes(serialBytes)

	clientKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, "", err
	}

	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName: id,
		},
		NotBefore: notBefore,
		NotAfter:  notAfter,
		KeyUsage:  x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{
			x509.ExtKeyUsageClientAuth,
		},
	}

	der, err := x509.CreateCertificate(rand.Reader, template, caCert, &clientKey.PublicKey, caKey)
	if err != nil {
		return nil, nil, "", err
	}

	keyDER, err := x509.MarshalPKCS8PrivateKey(clientKey)
	if err != nil {
		return nil, nil, "", err
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return certPEM, keyPEM, serialHex, nil
}

// ServerCACertPEM returns the server root CA certificate bytes.
func ServerCACertPEM(base string) ([]byte, error) {
	return os.ReadFile(serverCACertPath(base))
}
