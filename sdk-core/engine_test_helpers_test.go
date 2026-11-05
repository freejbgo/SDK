package sdkcore

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func resetEngineGlobals(t *testing.T) {
	t.Helper()
	SessionURL = ""
	Version = ""
	bootstrapRoundTripper = nil
	bootstrapDialContext = nil
	tunnelDialContext = nil
	clearDialAddrCooldowns()
	tunnelSnap = nil
	engineLogWriter = os.Stderr
	sessionInstanceID = ""
	sessionKey = ""
	mu.Lock()
	for _, ln := range listeners {
		_ = ln.Close()
	}
	listeners = nil
	ruleLocalPorts = nil
	state = 0
	mu.Unlock()
	forwardMu.Lock()
	for _, c := range activeConns {
		_ = c.Close()
	}
	activeConns = nil
	forwardMu.Unlock()
	t.Cleanup(func() {
		SessionURL = ""
		Version = ""
		bootstrapRoundTripper = nil
		bootstrapDialContext = nil
		tunnelDialContext = nil
		clearDialAddrCooldowns()
		tunnelSnap = nil
		engineLogWriter = os.Stderr
		sessionInstanceID = ""
		mu.Lock()
		for _, ln := range listeners {
			_ = ln.Close()
		}
		listeners = nil
		ruleLocalPorts = nil
		state = 0
		mu.Unlock()
		forwardMu.Lock()
		for _, c := range activeConns {
			_ = c.Close()
		}
		activeConns = nil
		forwardMu.Unlock()
	})
}

func dialLoopbackTLS(t *testing.T, port int) net.Conn {
	t.Helper()
	time.Sleep(25 * time.Millisecond)
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := tls.DialWithDialer(&d, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), &tls.Config{
		InsecureSkipVerify: true,
	})
	if err != nil {
		t.Fatalf("tls dial 127.0.0.1:%d: %v", port, err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func shieldExampleCert() (tls.Certificate, []byte, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "shield.example"},
		DNSNames:     []string{"shield.example"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	certPEM := caPEM
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	return cert, caPEM, err
}

var engineLogAllowedFields = map[string]struct{}{
	"time":       {},
	"level":      {},
	"msg":        {},
	"instanceId": {},
	"nodeHost":   {},
	"localPort":  {},
	"nodePort":   {},
	"code":       {},
	"rttMs":      {},
}

func parseEngineLogLines(t *testing.T, raw string) []map[string]json.RawMessage {
	t.Helper()
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var lines []map[string]json.RawMessage
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			t.Fatalf("log line is not JSON: %q: %v", line, err)
		}
		lines = append(lines, obj)
	}
	return lines
}

func assertEngineLogFieldNamesP784(t *testing.T, lines []map[string]json.RawMessage) {
	t.Helper()
	for i, obj := range lines {
		for name := range obj {
			if name == "key" {
				t.Fatalf("log line %d has forbidden field key", i)
			}
			if _, ok := engineLogAllowedFields[name]; !ok {
				t.Fatalf("log line %d field %q not allowed", i, name)
			}
		}
	}
}

func assertEngineLogNoPEMInValuesP784(t *testing.T, lines []map[string]json.RawMessage) {
	t.Helper()
	for i, obj := range lines {
		for name, raw := range obj {
			val := string(raw)
			if strings.Contains(val, "BEGIN CERTIFICATE") || strings.Contains(val, "BEGIN PRIVATE KEY") || strings.Contains(val, "BEGIN RSA PRIVATE KEY") {
				t.Fatalf("log line %d field %q contains PEM material", i, name)
			}
		}
	}
}

func assertEngineLogValuesP785(t *testing.T, lines []map[string]json.RawMessage, forbidden ...string) {
	t.Helper()
	for i, obj := range lines {
		for name, raw := range obj {
			val := string(raw)
			for _, sub := range forbidden {
				if strings.Contains(val, sub) {
					t.Fatalf("log line %d field %q contains forbidden value fragment %q", i, name, sub)
				}
			}
		}
	}
}
