package agent_test

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/nodeconfig"
	"shield/node-agent/internal/nodesecret"
)

func TestRunExits2OnHeartbeat401P622(t *testing.T) {
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/node/heartbeat" {
			t.Errorf("path: %s", r.URL.Path)
		}
		if got := r.Header.Get("X-Node-Secret"); got == "" {
			t.Error("missing secret header")
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer stub.Close()

	dir := t.TempDir()
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}

	listenPort := freePort(t)
	fakeGost := buildFakeGost(t)
	t.Setenv("SHIELD_FAKE_GOST_PORT", itoa(listenPort))

	cfg := nodeconfig.File{
		ControlURL: stub.URL,
		NodeID:     "00000000-0000-4000-8000-000000000001",
		SecretFile: secretPath,
	}

	var mu sync.Mutex
	starts := 0
	done := make(chan int, 1)
	go func() {
		code := agent.Run(agent.Options{
			Config:   cfg,
			GostBin:  fakeGost,
			GostArgs: nil,
			WorkDir:  dir,
			OnChildStart: func(pid int) {
				mu.Lock()
				starts++
				mu.Unlock()
			},
		})
		done <- code
	}()

	waitTCPReady(t, listenPort, 5*time.Second)

	select {
	case code := <-done:
		if code != 2 {
			t.Fatalf("exit code: %d want 2", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for agent exit")
	}

	mu.Lock()
	nStarts := starts
	mu.Unlock()
	if nStarts != 1 {
		t.Fatalf("gost start count: %d want 1 (no restart after 401)", nStarts)
	}

	waitPortClosed(t, listenPort, 2*time.Second)
}

func TestRunExits2On401ViaMainP622(t *testing.T) {
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer stub.Close()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "node.json")
	secretPath := filepath.Join(dir, "secret")
	if err := nodesecret.WriteTestSecret(secretPath, nodesecret.ValidTestSecret()); err != nil {
		t.Fatalf("secret: %v", err)
	}
	cfgJSON := `{"controlUrl":` + quote(stub.URL) + `,"nodeId":"00000000-0000-4000-8000-000000000001","secretFile":` + quote(secretPath) + `}`
	if err := os.WriteFile(cfgPath, []byte(cfgJSON), 0o644); err != nil {
		t.Fatalf("config: %v", err)
	}

	bin := buildNodeAgent(t)
	cmd := exec.Command(bin, "run")
	cmd.Env = append(os.Environ(),
		"SHIELD_NODE_CONFIG="+cfgPath,
		"GOST_BIN=/bin/true",
	)
	err := cmd.Run()
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("run: %v", err)
	}
	if exitErr.ExitCode() != 2 {
		t.Fatalf("exit code: %d want 2", exitErr.ExitCode())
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

func buildFakeGost(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "fakegost")
	cmd := exec.Command("go", "build", "-o", out, ".")
	cmd.Dir = "testdata/fakegost"
	if out2, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fakegost: %v\n%s", err, out2)
	}
	return out
}

func waitTCPReady(t *testing.T, port int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	addr := net.JoinHostPort("127.0.0.1", itoa(port))
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			conn.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("port %d not listening within %v", port, timeout)
}

func waitPortClosed(t *testing.T, port int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	addr := net.JoinHostPort("127.0.0.1", itoa(port))
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err != nil {
			return
		}
		conn.Close()
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("port %d still listening", port)
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

// distinctFreePorts returns n distinct loopback TCP ports (best-effort uniqueness for parallel-safe tests).
func distinctFreePorts(t *testing.T, n int) []int {
	t.Helper()
	if n <= 0 {
		return nil
	}
	out := make([]int, 0, n)
	seen := make(map[int]struct{}, n)
	for len(out) < n {
		p := freePort(t)
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

// loopbackListenPort listens on 127.0.0.1:0 and returns the listener plus the chosen port.
// The caller must close the listener when finished.
func loopbackListenPort(t *testing.T) (net.Listener, int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen loopback:0: %v", err)
	}
	return ln, ln.Addr().(*net.TCPAddr).Port
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// gostListenAddr returns the addr form fake gost uses for a TCP listener ("<port>").
func gostListenAddr(port int) string {
	return ":" + itoa(port)
}

func quote(s string) string {
	return `"` + s + `"`
}
