package agent_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("SHIELD_SERVER_CERT") == "" {
		// Keep integration tests off the host install tree (/etc/shield).
		os.Setenv("SHIELD_SERVER_CERT", filepath.Join(os.TempDir(), "shield-agent-test-missing-server.crt"))
	}
	os.Exit(m.Run())
}