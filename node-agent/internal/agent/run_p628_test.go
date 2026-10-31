package agent_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunExits2WhenSecretFileHasSecondLineP628(t *testing.T) {
	secret := nodesecret.ValidTestSecret()
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Node-Secret"); got != secret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer stub.Close()

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := os.WriteFile(secretPath, []byte(secret+"\nsecond\n"), 0o600); err != nil {
		t.Fatalf("write secret: %v", err)
	}

	cfg := nodeconfig.File{
		ControlURL: stub.URL,
		NodeID:     "00000000-0000-4000-8000-000000000001",
		SecretFile: secretPath,
	}

	done := make(chan int, 1)
	go func() {
		done <- agent.Run(agent.Options{
			Config:  cfg,
			GostBin: "/bin/true",
			WorkDir: dir,
		})
	}()

	select {
	case code := <-done:
		if code != 2 {
			t.Fatalf("exit code: %d want 2", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for agent exit")
	}
}
