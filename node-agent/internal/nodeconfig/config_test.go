package nodeconfig_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"shield/node-agent/internal/nodeconfig"
)

func TestValidateControlURLRejectsBadHTTPP620(t *testing.T) {
	cases := []string{
		"",
		"not-a-url",
		"http://example.com",
		"http://192.168.0.1:8080",
		"ftp://127.0.0.1",
	}
	for _, raw := range cases {
		if err := nodeconfig.ValidateControlURL(raw); err == nil {
			t.Fatalf("ValidateControlURL(%q): expected error", raw)
		}
	}
}

func TestValidateControlURLAcceptsLocalHTTP(t *testing.T) {
	for _, raw := range []string{"http://127.0.0.1", "http://127.0.0.1:8080"} {
		if err := nodeconfig.ValidateControlURL(raw); err != nil {
			t.Fatalf("ValidateControlURL(%q): %v", raw, err)
		}
	}
}

func TestRunExits2OnBadControlURLP620(t *testing.T) {
	bin := buildNodeAgent(t)
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "node.json")
	if err := os.WriteFile(cfgPath, []byte(`{
		"controlUrl":"http://bad.example",
		"nodeId":"00000000-0000-4000-8000-000000000001",
		"secretFile":"/tmp/secret"
	}`), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cmd := exec.Command(bin, "run")
	cmd.Env = append(os.Environ(), "SHIELD_NODE_CONFIG="+cfgPath, "GOST_BIN=/bin/false")
	err := cmd.Run()
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("run: %v", err)
	}
	if exitErr.ExitCode() != 2 {
		t.Fatalf("exit code: %d want 2", exitErr.ExitCode())
	}
}

func TestHeartbeatURLTrailingSlashP621(t *testing.T) {
	got, err := nodeconfig.HeartbeatURL("https://shield.example/")
	if err != nil {
		t.Fatalf("HeartbeatURL: %v", err)
	}
	want := "https://shield.example/v1/node/heartbeat"
	if got != want {
		t.Fatalf("url: %q want %q", got, want)
	}
}

func buildNodeAgent(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "node-agent")
	cmd := exec.Command("go", "build", "-o", out, ".")
	cmd.Dir = filepath.Join("..", "..", "cmd", "node-agent")
	if out2, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out2)
	}
	return out
}
