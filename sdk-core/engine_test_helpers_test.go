package sdkcore

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"shield/testwait"
)

// holdProbeTCPUntilPeerClose drains the probe TCP conn until the client hangs up
// (per-access timeout) without upgrading to TLS.
func holdProbeTCPUntilPeerClose(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 1024)
	for {
		_, err := conn.Read(buf)
		if err != nil {
			return
		}
	}
}

// blockProbeTCPNoTLS keeps a probe TCP accept open without TLS and without reading
// application data, so the client blocks in TLS handshake until probe timeout.
func blockProbeTCPNoTLS(conn net.Conn, hold time.Duration) {
	defer conn.Close()
	if hold > 0 {
		testwait.SleepUntil(time.Now().Add(hold))
	}
}

// waitForProbeIdle polls until access-point probes finish (Init is synchronous but
// TLS stub handlers may still be winding down).
func waitForProbeIdle(t *testing.T, timeout time.Duration) {
	t.Helper()
	testwait.PollUntil(t, timeout, "probe idle", func() bool {
		return atomic.LoadInt32(&probeInFlight) == 0
	})
}

func waitLoopbackTCPReadyOn(t *testing.T, host string, port int, timeout time.Duration) {
	t.Helper()
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	testwait.PollUntil(t, timeout, fmt.Sprintf("TCP ready on %s", addr), func() bool {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err != nil {
			return false
		}
		conn.Close()
		return true
	})
}

func waitLoopbackTCPClosedOn(t *testing.T, host string, port int, timeout time.Duration) {
	t.Helper()
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	testwait.PollUntil(t, timeout, fmt.Sprintf("TCP closed on %s", addr), func() bool {
		conn, err := net.DialTimeout("tcp", addr, 50*time.Millisecond)
		if err != nil {
			return true
		}
		conn.Close()
		return false
	})
}

// releaseTCPListenPort waits for in-flight probes and for 127.0.0.1:port to stop accepting.
func releaseTCPListenPort(t *testing.T, port int) {
	t.Helper()
	waitForProbeIdle(t, 3*time.Second)
	waitLoopbackTCPClosedOn(t, "127.0.0.1", port, 3*time.Second)
}

func releaseTCPListenPortDualStack(t *testing.T, port int) {
	t.Helper()
	waitForProbeIdle(t, 3*time.Second)
	waitLoopbackTCPClosedOn(t, "127.0.0.1", port, 3*time.Second)
	waitLoopbackTCPClosedOn(t, "::1", port, 3*time.Second)
}

func releaseTCPListenPortOnHosts(t *testing.T, port int, hosts ...string) {
	t.Helper()
	waitForProbeIdle(t, 3*time.Second)
	for _, host := range hosts {
		waitLoopbackTCPClosedOn(t, host, port, 3*time.Second)
	}
}

func waitElapsedSince(t *testing.T, anchor time.Time, d time.Duration, desc string) {
	t.Helper()
	testwait.WaitElapsedSince(t, anchor, d, desc)
}

func waitProbeConnUnreadable(t *testing.T, conn net.Conn, timeout time.Duration) {
	t.Helper()
	buf := make([]byte, 1)
	testwait.PollUntil(t, timeout, "probe TCP closed", func() bool {
		_ = conn.SetReadDeadline(time.Now().Add(30 * time.Millisecond))
		_, err := conn.Read(buf)
		return err != nil
	})
}

func waitProbeClosingBeforeInit(t *testing.T, timeout time.Duration, initDone <-chan int, closing *atomic.Bool) {
	t.Helper()
	testwait.PollUntilUnlessRecv(t, timeout, "probe began closing", func() bool {
		return closing.Load()
	}, initDone, func(got int) {
		t.Fatalf("Init returned %d before probe began closing", got)
	})
}

func waitSignal(t *testing.T, ch <-chan struct{}, timeout time.Duration, desc string) {
	t.Helper()
	testwait.WaitForStarted(t, ch, timeout, desc)
}

func waitIntChan(t *testing.T, ch <-chan int, timeout time.Duration, timeoutMsg string, fn func(int)) {
	t.Helper()
	testwait.WaitChan(t, ch, timeout, timeoutMsg, fn)
}

// probeTCPNoTLSHold blocks a probe TCP accept through probePerAccessBudget.
func probeTCPNoTLSHold() time.Duration {
	return probePerAccessBudget + 100*time.Millisecond
}

func activeRelayConnCount() int {
	forwardMu.Lock()
	n := len(activeConns)
	forwardMu.Unlock()
	return n
}

func waitForActiveRelayConns(t *testing.T, want int, timeout time.Duration) {
	t.Helper()
	testwait.PollUntil(t, timeout, fmt.Sprintf("active relay conns = %d", want), func() bool {
		return activeRelayConnCount() == want
	})
}

func revertEngineAfterFailedInit() {
	atomic.AddInt32(&suppressListenerExit, 1)
	defer atomic.AddInt32(&suppressListenerExit, -1)

	closeRelayLocalConns()
	mu.Lock()
	closeUDPListeners()
	closeActiveConns()
	closeListeners()
	listeners = nil
	ruleLocalPorts = nil
	configuredPortRemap = nil
	clearAllPlayerAddr()
	tunnelSnap = nil
	state = 0
	sessionInstanceID = ""
	sessionKey = ""
	bootstrapListAt = time.Time{}
	mu.Unlock()

	waitEngineConnsDrained(3 * time.Second)
}

func mustInit150(t *testing.T, instance, key string) {
	t.Helper()
	const maxAttempts = 5
	var last int
	for attempt := 0; attempt < maxAttempts; attempt++ {
		last = Init(instance, key)
		if last == 150 {
			return
		}
		revertEngineAfterFailedInit()
		if attempt+1 < maxAttempts {
			time.Sleep(time.Duration(attempt+1) * 25 * time.Millisecond)
		}
	}
	t.Fatalf("Init = %d, want 150 after %d attempts", last, maxAttempts)
}

func setSessionURLForTest(url string) {
	setSessionURLHook(url)
}

func setBootstrapRoundTripperForTest(rt http.RoundTripper) {
	testHookMu.Lock()
	bootstrapRoundTripper = rt
	testHookMu.Unlock()
}

func setBootstrapDialContextForTest(fn func(context.Context, string, string) (net.Conn, error)) {
	testHookMu.Lock()
	bootstrapDialContext = fn
	testHookMu.Unlock()
}

func setTunnelDialContextForTest(fn func(context.Context, string, string) (net.Conn, error)) {
	testHookMu.Lock()
	tunnelDialContext = fn
	testHookMu.Unlock()
}

func clearTunnelDialContextForTest() {
	testHookMu.Lock()
	tunnelDialContext = nil
	testHookMu.Unlock()
}

func setTunnelUDPDialContextForTest(fn func(context.Context, string, string) (net.Conn, error)) {
	testHookMu.Lock()
	tunnelUDPDialContext = fn
	testHookMu.Unlock()
}

func clearTunnelUDPDialContextForTest() {
	testHookMu.Lock()
	tunnelUDPDialContext = nil
	testHookMu.Unlock()
}

func teardownEngineGlobals() {
	atomic.AddInt32(&suppressListenerExit, 1)
	defer atomic.AddInt32(&suppressListenerExit, -1)

	closeRelayLocalConns()
	mu.Lock()
	closeUDPListeners()
	closeActiveConns()
	for _, ln := range listeners {
		_ = ln.Close()
	}
	listeners = nil
	ruleLocalPorts = nil
	configuredPortRemap = nil
	clearAllPlayerAddr()
	tunnelSnap = nil
	state = 0
	mu.Unlock()

	waitEngineConnsDrained(3 * time.Second)

	testHookMu.Lock()
	SessionURL = ""
	Version = ""
	bootstrapRoundTripper = nil
	bootstrapDialContext = nil
	tunnelDialContext = nil
	testHookMu.Unlock()
	resetDeviceIDTestState()
	clearDialAddrCooldowns()
	engineLogWriter = os.Stderr
	mu.Lock()
	sessionInstanceID = ""
	sessionKey = ""
	sessionCertSerial = ""
	mu.Unlock()
}

func waitEngineConnsDrained(timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		forwardMu.Lock()
		n := len(activeConns)
		forwardMu.Unlock()
		if n == 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// engineIntegrationTestMu serializes tests that mutate package-level engine state.
// sdk-core integration tests share listeners and session hooks; -count=2 with default
// -parallel otherwise flakes (e.g. TestEngineLogShapeP784 pong wait).
var engineIntegrationTestMu sync.Mutex

func resetEngineGlobals(t *testing.T) {
	t.Helper()
	engineIntegrationTestMu.Lock()
	teardownEngineGlobals()
	t.Cleanup(func() {
		teardownEngineGlobals()
		engineIntegrationTestMu.Unlock()
	})
}

// tcpListenerPort returns the bound TCP port for a listener on 127.0.0.1:0 or [::1]:0.
func tcpListenerPort(t *testing.T, ln net.Listener) int {
	t.Helper()
	_, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("listener addr %q: %v", ln.Addr().String(), err)
	}
	p, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("parse listener port: %v", err)
	}
	return p
}

// mustSharedListenPort returns a TCP port P for which both host1:P and host2:P
// can be listened on. Separate loopback addresses (e.g. 127.0.0.1 vs 127.0.0.2)
// do not share one ephemeral bind — pick P from host1:0, then verify host2:P.
func mustSharedListenPort(t *testing.T, host1, host2 string) int {
	t.Helper()
	for attempt := 0; attempt < 150; attempt++ {
		ln1, err := net.Listen("tcp", net.JoinHostPort(host1, "0"))
		if err != nil {
			t.Fatalf("listen %s:0: %v", host1, err)
		}
		p := tcpListenerPort(t, ln1)
		_ = ln1.Close()

		ln2, err := net.Listen("tcp", net.JoinHostPort(host2, strconv.Itoa(p)))
		if err != nil {
			continue
		}
		_ = ln2.Close()
		return p
	}
	t.Fatalf("no shared TCP port found for %s and %s after retries", host1, host2)
	return 0
}

// mustSharedListenPortHosts returns P such that Listen(host:P) succeeds for every host
// (used when bootstrap uses one nodePort across multiple loopback dial addresses).
func mustSharedListenPortHosts(t *testing.T, hosts ...string) int {
	t.Helper()
	if len(hosts) == 0 {
		t.Fatal("mustSharedListenPortHosts: no hosts")
	}
outer:
	for attempt := 0; attempt < 200; attempt++ {
		ln0, err := net.Listen("tcp", net.JoinHostPort(hosts[0], "0"))
		if err != nil {
			t.Fatalf("listen %s:0: %v", hosts[0], err)
		}
		p := tcpListenerPort(t, ln0)
		_ = ln0.Close()
		for _, h := range hosts[1:] {
			ln, err := net.Listen("tcp", net.JoinHostPort(h, strconv.Itoa(p)))
			if err != nil {
				continue outer
			}
			_ = ln.Close()
		}
		return p
	}
	t.Fatalf("no shared TCP port for hosts %v after retries", hosts)
	return 0
}

// tunnelTestLocalPort returns an ephemeral loopback TCP port for use as rule localPort in
// tunnel/bootstrap tests so parallel packages never fight over a shared fixed local port.
func tunnelTestLocalPort(t *testing.T, avoid ...int) int {
	t.Helper()
	if len(avoid) == 0 {
		return mustFreeTCPPortOn(t, "127.0.0.1")
	}
	bad := make(map[int]struct{}, len(avoid))
	for _, p := range avoid {
		bad[p] = struct{}{}
	}
	return mustFreeTCPPortOnExcluding(t, "127.0.0.1", bad)
}

// distinctTunnelTestLocalPorts returns n distinct ephemeral loopback ports for multi-rule tests.
// exclude lists ports on 127.0.0.1 already in use elsewhere in the same test (e.g. node stubs)
// so a brief ephemeral bind does not hand back a number that Init must listen on while the
// stub still holds the same port.
func distinctTunnelTestLocalPorts(t *testing.T, n int, exclude ...int) []int {
	t.Helper()
	if n <= 0 {
		return nil
	}
	bad := make(map[int]struct{}, len(exclude)+n)
	for _, p := range exclude {
		bad[p] = struct{}{}
	}
	out := make([]int, 0, n)
	for len(out) < n {
		p := mustFreeTCPPortOnExcluding(t, "127.0.0.1", bad)
		if _, ok := bad[p]; ok {
			continue
		}
		bad[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

// bootstrapStubNodePort values appear only in bootstrap JSON when no test listens on the
// node TCP port (Init fails early, or tunnelDialContext bypasses dial). Rule localPort in
// those cases uses tunnelTestLocalPort; tests that stand up real listeners pick ephemeral
// ports and exclude addresses already bound on 127.0.0.1 (see distinctTunnelTestLocalPorts).
const bootstrapStubNodePort = 49152

// bootstrapStubNodePort2 is a second distinct placeholder nodePort for multi-rule JSON stubs.
const bootstrapStubNodePort2 = 49153

// mustFreeTCPPortOn returns an ephemeral port briefly bound on host (then closed),
// for tests that need a second distinct port on the same host.
func mustFreeTCPPortOn(t *testing.T, host string) int {
	t.Helper()
	return mustFreeTCPPortOnExcluding(t, host, nil)
}

// mustFreeTCPPortOnExcluding is like mustFreeTCPPortOn but skips ports present in exclude.
func mustFreeTCPPortOnExcluding(t *testing.T, host string, exclude map[int]struct{}) int {
	t.Helper()
	for attempt := 0; attempt < 256; attempt++ {
		ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
		if err != nil {
			t.Fatalf("listen %s:0: %v", host, err)
		}
		p := tcpListenerPort(t, ln)
		_ = ln.Close()
		if exclude != nil {
			if _, bad := exclude[p]; bad {
				continue
			}
		}
		return p
	}
	t.Fatalf("no free TCP port on %s after retries (exclusions may be too large)", host)
	return 0
}

func dialLoopbackTLS(t *testing.T, port int) net.Conn {
	t.Helper()
	waitLoopbackTCPReadyOn(t, "127.0.0.1", port, 5*time.Second)
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	var conn net.Conn
	testwait.PollUntil(t, 5*time.Second, fmt.Sprintf("TLS dial %s", addr), func() bool {
		d := net.Dialer{Timeout: time.Second}
		c, err := tls.DialWithDialer(&d, "tcp", addr, &tls.Config{InsecureSkipVerify: true})
		if err != nil {
			return false
		}
		conn = c
		return true
	})
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func shieldExampleCert() (tls.Certificate, []byte, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "shield.example"},
		DNSNames:     []string{"shield.example"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	certPEM := caPEM
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	return cert, caPEM, err
}

var engineLogAllowedFields = map[string]struct{}{
	"time":       {},
	"level":      {},
	"msg":        {},
	"instanceId": {},
	"nodeHost":   {},
	"localPort":  {},
	"nodePort":   {},
	"code":       {},
	"rttMs":      {},
}

func parseEngineLogLines(t *testing.T, raw string) []map[string]json.RawMessage {
	t.Helper()
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var lines []map[string]json.RawMessage
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			t.Fatalf("log line is not JSON: %q: %v", line, err)
		}
		lines = append(lines, obj)
	}
	return lines
}

func assertEngineLogFieldNamesP784(t *testing.T, lines []map[string]json.RawMessage) {
	t.Helper()
	for i, obj := range lines {
		for name := range obj {
			if name == "key" {
				t.Fatalf("log line %d has forbidden field key", i)
			}
			if _, ok := engineLogAllowedFields[name]; !ok {
				t.Fatalf("log line %d field %q not allowed", i, name)
			}
		}
	}
}

func assertEngineLogNoPEMInValuesP784(t *testing.T, lines []map[string]json.RawMessage) {
	t.Helper()
	for i, obj := range lines {
		for name, raw := range obj {
			val := string(raw)
			if strings.Contains(val, "BEGIN CERTIFICATE") || strings.Contains(val, "BEGIN PRIVATE KEY") || strings.Contains(val, "BEGIN RSA PRIVATE KEY") {
				t.Fatalf("log line %d field %q contains PEM material", i, name)
			}
		}
	}
}

func assertEngineLogValuesP785(t *testing.T, lines []map[string]json.RawMessage, forbidden ...string) {
	t.Helper()
	for i, obj := range lines {
		for name, raw := range obj {
			val := string(raw)
			for _, sub := range forbidden {
				if strings.Contains(val, sub) {
					t.Fatalf("log line %d field %q contains forbidden value fragment %q", i, name, sub)
				}
			}
		}
	}
}
