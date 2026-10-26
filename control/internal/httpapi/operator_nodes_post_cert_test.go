package httpapi_test

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"testing"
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
		"dialAddr":"203.0.113.92",
		"egressIp":"203.0.113.93",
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
		"dialAddr":"203.0.113.94",
		"egressIp":"203.0.113.95",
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
