package ca_test

import (
	"os"
	"path/filepath"
	"testing"

	"shield/control/internal/ca"
)

func TestServerCAStartupDirPermissions(t *testing.T) {
	base := t.TempDir()
	if err := ca.EnsureServerCAOnStartup(base); err != nil {
		t.Fatalf("EnsureServerCAOnStartup: %v", err)
	}
	assertDirMode(t, base, 0o700)
	assertDirMode(t, filepath.Join(base, "instances"), 0o700)
}

func assertDirMode(t *testing.T, path string, want os.FileMode) {
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if !info.IsDir() {
		t.Fatalf("%s is not a directory", path)
	}
	if info.Mode().Perm() != want {
		t.Fatalf("%s mode is %#o, want %#o", path, info.Mode().Perm(), want)
	}
}
