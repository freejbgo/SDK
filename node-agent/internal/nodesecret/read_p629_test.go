package nodesecret_test

import (
	"os"
	"path/filepath"
	"testing"

	"shield/node-agent/internal/nodesecret"
)

func TestReadPreservesLeadingSpaceP629(t *testing.T) {
	secret := nodesecret.ValidTestSecret()
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte(" "+secret+"\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := nodesecret.Read(path)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got == secret {
		t.Fatal("leading space must not authenticate")
	}
	if got != secret+"x" {
		t.Fatalf("credential: %q want %q", got, secret+"x")
	}
}
