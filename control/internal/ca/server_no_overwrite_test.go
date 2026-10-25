package ca_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"shield/control/internal/ca"
)

func TestServerCANoOverwriteOnSecondStartup(t *testing.T) {
	base := t.TempDir()
	if err := ca.EnsureServerCAOnStartup(base); err != nil {
		t.Fatalf("first startup: %v", err)
	}
	keyPath := filepath.Join(base, "ca.key")
	before, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key: %v", err)
	}
	if err := ca.EnsureServerCAOnStartup(base); err != nil {
		t.Fatalf("second startup: %v", err)
	}
	after, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key again: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("ca.key bytes changed after second startup")
	}
}
