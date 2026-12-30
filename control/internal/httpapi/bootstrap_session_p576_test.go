package httpapi_test

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func postSession150Response(t *testing.T, srvURL, instanceID, keyPlain string, edit func(*http.Request)) (raw []byte) {
	t.Helper()
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	resp, raw := postSessionWithRequest(t, srvURL, body, edit)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if out.Code != 150 {
		t.Fatalf("code: %d body=%s", out.Code, raw)
	}
	return raw
}

func parseSession150PEMs(t *testing.T, raw []byte) (clientCert, clientKey, serverCA string, expireAt string) {
	t.Helper()
	var out struct {
		ClientCertPem string `json:"clientCertPem"`
		ClientKeyPem  string `json:"clientKeyPem"`
		ServerCaPem   string `json:"serverCaPem"`
		ExpireAt      string `json:"expireAt"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out.ClientCertPem, out.ClientKeyPem, out.ServerCaPem, out.ExpireAt
}

func TestSessionClientIPNativeIPv6XFFP576(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "2001:0DB8::8")
	})
	var out struct {
		ClientIP string `json:"clientIp"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.ClientIP != "2001:db8::8" {
		t.Fatalf("clientIp: %q", out.ClientIP)
	}
	if strings.ContainsAny(out.ClientIP, "[]") {
		t.Fatalf("clientIp brackets: %q", out.ClientIP)
	}
}

func TestSessionUppercaseInstanceIDP577(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	upper := strings.ToUpper(instanceID)
	body := sessionBody(upper, keyPlain, "windows", "0.1.0")
	resp, raw := postSession(t, srvURL, body)
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionDeviceLimitOneStill150P578(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE instances SET device_limit = 1 WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)
	resp, raw := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionClientCertCNP579(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	clientCertPEM, _, _, _ := parseSession150PEMs(t, raw)
	block, _ := pem.Decode([]byte(clientCertPEM))
	if block == nil {
		t.Fatal("client cert pem")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}
	wantCN := strings.ToLower(instanceID)
	if cert.Subject.CommonName != wantCN {
		t.Fatalf("CN: %q want %q", cert.Subject.CommonName, wantCN)
	}
}

func TestSessionClientCertSinglePEMP580(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	clientCertPEM, _, _, _ := parseSession150PEMs(t, raw)
	if strings.Count(clientCertPEM, "BEGIN CERTIFICATE") != 1 {
		t.Fatalf("cert blocks: %q", clientCertPEM)
	}
}

func TestSessionClientCertSinglePEMDualAccessPointP581(t *testing.T) {
	_, srvURL, _, _, instanceID, keyPlain := setupSessionBootstrap150WithNodeBody(t, []byte(`{
		"name":"node-p581",
		"host":"node-p581.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["203.0.113.21"],
		"region":"cn",
		"isp":""
	}`))
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		AccessPoints  []any  `json:"accessPoints"`
		ClientCertPem string `json:"clientCertPem"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.AccessPoints) != 2 {
		t.Fatalf("accessPoints: %d", len(out.AccessPoints))
	}
	if strings.Count(out.ClientCertPem, "BEGIN CERTIFICATE") != 1 {
		t.Fatalf("cert blocks: %q", out.ClientCertPem)
	}
}

func TestSessionClientCertKeyUsageP582(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	clientCertPEM, _, _, _ := parseSession150PEMs(t, raw)
	block, _ := pem.Decode([]byte(clientCertPEM))
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		t.Fatalf("key usage: %v", cert.KeyUsage)
	}
	if len(cert.ExtKeyUsage) != 1 || cert.ExtKeyUsage[0] != x509.ExtKeyUsageClientAuth {
		t.Fatalf("eku: %v", cert.ExtKeyUsage)
	}
}

func TestSessionClientKeyPKCS8P583(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	_, clientKeyPEM, _, _ := parseSession150PEMs(t, raw)
	block, rest := pem.Decode([]byte(clientKeyPEM))
	if block == nil {
		t.Fatal("key pem")
	}
	if block.Type != "PRIVATE KEY" {
		t.Fatalf("type: %q", block.Type)
	}
	if len(rest) != 0 {
		t.Fatalf("extra pem: %q", rest)
	}
	if _, err := x509.ParsePKCS8PrivateKey(block.Bytes); err != nil {
		t.Fatalf("parse key: %v", err)
	}
	if _, err := x509.ParseCertificate(block.Bytes); err == nil {
		t.Fatal("key bytes parsed as certificate")
	}
}

func TestSessionClientCertValidityP584(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	var dbNow time.Time
	if err := pool.QueryRow(ctx, `SELECT now()`).Scan(&dbNow); err != nil {
		t.Fatalf("now: %v", err)
	}
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	clientCertPEM, _, _, expireAtStr := parseSession150PEMs(t, raw)
	block, _ := pem.Decode([]byte(clientCertPEM))
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	wantNotBefore := dbNow.UTC().Add(-120 * time.Second)
	wantNotAfter := dbNow.UTC().Add(1 * time.Hour)
	if cert.NotBefore.Sub(wantNotBefore) > 2*time.Second || wantNotBefore.Sub(cert.NotBefore) > 2*time.Second {
		t.Fatalf("notBefore: got %v want ~%v", cert.NotBefore, wantNotBefore)
	}
	if cert.NotAfter.Sub(wantNotAfter) > 2*time.Second || wantNotAfter.Sub(cert.NotAfter) > 2*time.Second {
		t.Fatalf("notAfter: got %v want ~%v", cert.NotAfter, wantNotAfter)
	}
	expireAt, err := time.Parse(time.RFC3339Nano, expireAtStr)
	if err != nil {
		t.Fatalf("expireAt parse: %v", err)
	}
	if !expireAt.Equal(cert.NotAfter.UTC()) {
		t.Fatalf("expireAt: %v cert.NotAfter: %v", expireAt, cert.NotAfter)
	}
}

func TestSessionCertSerialP585(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()

	postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	postSession150Response(t, srvURL, instanceID, keyPlain, nil)

	rows, err := pool.Query(ctx, `
		SELECT cert_serial FROM sessions WHERE instance_id = $1 ORDER BY created_at ASC
	`, instanceID)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	var serials []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatalf("scan: %v", err)
		}
		serials = append(serials, s)
	}
	if len(serials) != 2 {
		t.Fatalf("sessions: %v", serials)
	}
	for _, s := range serials {
		if len(s) != 32 {
			t.Fatalf("serial len: %q", s)
		}
		if s != strings.ToLower(s) {
			t.Fatalf("serial case: %q", s)
		}
		for _, c := range s {
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				t.Fatalf("serial hex: %q", s)
			}
		}
	}
	if serials[0] == serials[1] {
		t.Fatalf("serials equal: %q", serials[0])
	}
}

func TestSessionServerCaPemBytesP586(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	caDir := os.Getenv("CA_DIR")
	raw1 := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	raw2 := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	_, _, server1, _ := parseSession150PEMs(t, raw1)
	_, _, server2, _ := parseSession150PEMs(t, raw2)
	if server1 != server2 {
		t.Fatal("serverCaPem changed between boots")
	}
	want, err := os.ReadFile(caDir + "/ca.crt")
	if err != nil {
		t.Fatalf("read ca: %v", err)
	}
	if server1 != string(want) {
		t.Fatalf("serverCaPem mismatch")
	}
}

func TestSessionClientCertSignedByInstanceCAP587(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	caDir := os.Getenv("CA_DIR")
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	clientCertPEM, _, serverCAPEM, _ := parseSession150PEMs(t, raw)

	instID, err := uuid.Parse(instanceID)
	if err != nil {
		t.Fatalf("uuid: %v", err)
	}
	id := strings.ToLower(instID.String())
	instCertPath := caDir + "/instances/" + id + ".crt"
	clientBlock, _ := pem.Decode([]byte(clientCertPEM))
	if clientBlock == nil {
		t.Fatal("client cert pem")
	}
	clientCert, err := x509.ParseCertificate(clientBlock.Bytes)
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	serverBlock, _ := pem.Decode([]byte(serverCAPEM))
	serverCert, err := x509.ParseCertificate(serverBlock.Bytes)
	if err != nil {
		t.Fatalf("server ca: %v", err)
	}
	serverPool := x509.NewCertPool()
	serverPool.AddCert(serverCert)
	if _, err := clientCert.Verify(x509.VerifyOptions{Roots: serverPool}); err == nil {
		t.Fatal("client cert verified with server CA")
	}

	instCAPEM, err := os.ReadFile(instCertPath)
	if err != nil {
		t.Fatalf("read instance ca: %v", err)
	}
	instBlock, _ := pem.Decode(instCAPEM)
	instCA, err := x509.ParseCertificate(instBlock.Bytes)
	if err != nil {
		t.Fatalf("instance ca: %v", err)
	}
	instPool := x509.NewCertPool()
	instPool.AddCert(instCA)
	if _, err := clientCert.Verify(x509.VerifyOptions{Roots: instPool}); err != nil {
		t.Fatalf("client cert should verify with instance CA: %v", err)
	}
}
