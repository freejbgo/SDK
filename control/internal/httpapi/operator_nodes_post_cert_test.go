package httpapi_test

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func parseLeafCertPEM(t *testing.T, pemStr string) *x509.Certificate {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		t.Fatal("no PEM block in serverCertPem")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}
	return cert
}

func TestPostOperatorNodeCertSANDNSMatchesHost(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)
	host := "node-p358.example"

	body := []byte(`{
		"name":"node-p358",
		"host":"node-p358.example",
		"dialAddrs":["203.0.113.92"],
		"egressIps":["203.0.113.93"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ServerCertPem string `json:"serverCertPem"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	cert := parseLeafCertPEM(t, out.ServerCertPem)
	for _, name := range cert.DNSNames {
		if name == host {
			return
		}
	}
	t.Fatalf("SAN DNSNames %v missing %q", cert.DNSNames, host)
}

func TestPostOperatorNodeCertCNMatchesHost(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)
	host := "node-p359.example"

	body := []byte(`{
		"name":"node-p359",
		"host":"node-p359.example",
		"dialAddrs":["203.0.113.94"],
		"egressIps":["203.0.113.95"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ServerCertPem string `json:"serverCertPem"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	cert := parseLeafCertPEM(t, out.ServerCertPem)
	if cert.Subject.CommonName != host {
		t.Fatalf("CN: %q want %q", cert.Subject.CommonName, host)
	}
}

func createOperatorNodeCerts(t *testing.T, srvURL, token string, pLabel string, dialOctet, egressOctet int) (*x509.Certificate, []byte) {
	body := []byte(fmt.Sprintf(`{
		"name":"node-%s",
		"host":"node-%s.example",
		"dialAddrs":["203.0.113.%d"],
		"egressIps":["203.0.113.%d"],
		"region":"cn",
		"isp":""
	}`, pLabel, pLabel, dialOctet, egressOctet))
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ServerCertPem string `json:"serverCertPem"`
		ServerKeyPem  string `json:"serverKeyPem"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return parseLeafCertPEM(t, out.ServerCertPem), []byte(out.ServerKeyPem)
}

func TestPostOperatorNodeServerKeyPemIsPKCS8NotCertificate(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)
	_, keyPEM := createOperatorNodeCerts(t, srvURL, token, "p360", 96, 97)
	block, _ := pem.Decode(keyPEM)
	if block == nil {
		t.Fatal("no PEM block in serverKeyPem")
	}
	if _, err := x509.ParsePKCS8PrivateKey(block.Bytes); err != nil {
		t.Fatalf("parse PKCS8: %v", err)
	}
	if _, err := x509.ParseCertificate(block.Bytes); err == nil {
		t.Fatal("serverKeyPem parsed as certificate")
	}
}

func TestPostOperatorNodeCertKeyUsageAndEKU(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)
	cert, _ := createOperatorNodeCerts(t, srvURL, token, "p361", 98, 99)
	if cert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		t.Fatalf("key usage missing digital signature: %v", cert.KeyUsage)
	}
	if len(cert.ExtKeyUsage) != 1 || cert.ExtKeyUsage[0] != x509.ExtKeyUsageServerAuth {
		t.Fatalf("ext key usage: %v", cert.ExtKeyUsage)
	}
}

func TestPostOperatorNodeCertValidityMatchesDatabaseNow(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	cert, _ := createOperatorNodeCerts(t, srvURL, token, "p362", 100, 101)

	var dbNow time.Time
	if err := pool.QueryRow(ctx, "SELECT now()").Scan(&dbNow); err != nil {
		t.Fatalf("now: %v", err)
	}
	dbNow = dbNow.UTC()
	wantNotBefore := dbNow.Add(-120 * time.Second)
	wantNotAfter := dbNow.AddDate(0, 0, 397)
	const slack = 2 * time.Second

	if d := cert.NotBefore.Sub(wantNotBefore); d < -slack || d > slack {
		t.Fatalf("NotBefore %v want ~%v (delta %v)", cert.NotBefore, wantNotBefore, d)
	}
	if d := cert.NotAfter.Sub(wantNotAfter); d < -slack || d > slack {
		t.Fatalf("NotAfter %v want ~%v (delta %v)", cert.NotAfter, wantNotAfter, d)
	}
}

func TestPostOperatorNodeLeafCertIsNotCA(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)
	cert, _ := createOperatorNodeCerts(t, srvURL, token, "p363", 102, 103)
	if cert.IsCA {
		t.Fatal("leaf certificate is CA")
	}
}

