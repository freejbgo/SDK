package ca_test

import (
	"os"
	"path/filepath"
	"testing"

	"shield/control/internal/ca"
)

func TestServerCAFilePermissions(t *testing.T) {
	base := t.TempDir()
	if err := ca.EnsureServerCAOnStartup(base); err != nil {
		t.Fatalf("first startup: %v", err)
	}
	keyPath := filepath.Join(base, "ca.key")
	certPath := filepath.Join(base, "ca.crt")
	assertFileMode(t, keyPath, 0o600)
	assertFileMode(t, certPath, 0o644)

	if err := os.Chmod(keyPath, 0o644); err != nil {
		t.Fatalf("chmod key: %v", err)
	}
	if err := os.Chmod(certPath, 0o600); err != nil {
		t.Fatalf("chmod cert: %v", err)
	}
	if err := ca.EnsureServerCAOnStartup(base); err != nil {
		t.Fatalf("second startup: %v", err)
	}
	assertFileMode(t, keyPath, 0o600)
	assertFileMode(t, certPath, 0o644)
}

func assertFileMode(t *testing.T, path string, want os.FileMode) {
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if info.IsDir() {
		t.Fatalf("%s is a directory", path)
	}
	if info.Mode().Perm() != want {
		t.Fatalf("%s mode is %#o, want %#o", path, info.Mode().Perm(), want)
	}
}
