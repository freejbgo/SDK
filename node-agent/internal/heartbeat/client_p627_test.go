package heartbeat_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"shield/node-agent/internal/heartbeat"
	"shield/node-agent/internal/nodesecret"
)

func TestHeartbeatNot401WhenSecretFileEndsCRLFP627(t *testing.T) {
	secret := nodesecret.ValidTestSecret()
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte(secret+"\r\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	readSecret, err := nodesecret.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	missingCert := filepath.Join(t.TempDir(), "missing.crt")
	heartbeat.SetServerCertPathForTest(missingCert)
	t.Cleanup(func() { heartbeat.SetServerCertPathForTest("") })

	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Node-Secret"); got != secret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer stub.Close()

	body, err := heartbeat.BuildInitialBody()
	if err != nil {
		t.Fatalf("body: %v", err)
	}
	status, _, err := heartbeat.Post(context.Background(), stub.URL+"/v1/node/heartbeat", readSecret, body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if status == http.StatusUnauthorized {
		t.Fatal("heartbeat returned 401 with credential file ending in CRLF")
	}
	if status != http.StatusOK {
		t.Fatalf("status: %d want 200", status)
	}
}
