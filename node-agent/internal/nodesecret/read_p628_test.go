package nodesecret_test

import (
	"os"
	"path/filepath"
	"testing"

	"shield/node-agent/internal/nodesecret"
)

func TestReadSecondLineChangesCredentialP628(t *testing.T) {
	secret := nodesecret.ValidTestSecret()
	path := filepath.Join(t.TempDir(), "secret")
	content := secret + "\nsecond-line\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := nodesecret.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got == secret {
		t.Fatal("expected credential to include second line for auth mismatch")
	}
	if got != secret+"second-line" {
		t.Fatalf("credential: %q", got)
	}
}
