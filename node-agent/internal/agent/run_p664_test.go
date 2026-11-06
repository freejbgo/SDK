package agent_test

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"shield/node-agent/internal/nodesecret"
)

func TestRunAlignRewritesClientCAWhenSameLengthDifferentBytesP664(t *testing.T) {
	const (
		ruleID = "00000000-0000-4000-8000-000000000001"
	)
	listenPt := freePort(t)
	ruleName := "rule-" + ruleID
	originPort := freePort(t)
	caPem := "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	stalePem := strings.Replace(caPem, "MIIB", "MIIC", 1)
	if len(stalePem) != len(caPem) {
		t.Fatal("test setup: stale pem must match length")
	}

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	caDir := filepath.Join(dir, "client-ca")
	if err := os.MkdirAll(caDir, 0o755); err != nil {
		t.Fatal(err)
	}
	caPath := filepath.Join(caDir, ruleID+".crt")
	serverCert := filepath.Join(dir, "server.crt")
	serverKey := filepath.Join(dir, "server.key")
	for _, p := range []string{serverCert, serverKey} {
		if err := os.WriteFile(p, []byte("test"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(caPath, []byte(stalePem), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("SHIELD_CLIENT_CA_DIR", caDir)
	t.Setenv("SHIELD_SERVER_CERT", serverCert)
	t.Setenv("SHIELD_SERVER_KEY", serverKey)

	seed := seedRuleServiceJSON(t, ruleName, listenPt, serverCert, serverKey, caPath, net.JoinHostPort("127.0.0.1", itoa(originPort)))
	respBody := heartbeatServicesJSON(t, ruleName, listenPt, ruleID, caPem, originPort)

	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		writeHeartbeatOK(w, respBody)
	}))
	defer stub.Close()

	runAgentUntilCAContent(t, dir, secretPath, ruleID, stub.URL, seed, caPath, caPem)
}
