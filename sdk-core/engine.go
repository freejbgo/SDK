// Package sdkcore implements the Shield client session engine (bootstrap, local listeners, relay).
package sdkcore

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// SessionURL and Version are set at link time (-ldflags -X).
var (
	SessionURL string
	Version    string
)

type bootstrapRule struct {
	ID           string `json:"id"`
	LocalPort    int    `json:"localPort"`
	NodePort     int    `json:"nodePort"`
	LocalUDPPort int    `json:"localUdpPort,omitempty"`
	NodeUDPPort  int    `json:"nodeUdpPort,omitempty"`
}

type bootstrapAccessPoint struct {
	Host       string `json:"host"`
	DialAddr   string `json:"dialAddr"`
	Region     string `json:"region"`
	SpkiSha256 string `json:"spkiSha256"`
}

type tunnelSnapshot struct {
	rulesByLocal    map[int]bootstrapRule
	rulesByLocalUDP map[int]bootstrapRule
	accessPoint     bootstrapAccessPoint
	candidates   []bootstrapAccessPoint
	clientCert   tls.Certificate
	serverRoots  *x509.CertPool
}

// tunnelDialContext is production nil; tests may redirect node dials.
var tunnelDialContext func(ctx context.Context, network, addr string) (net.Conn, error)

// nodeVerifyRootsObserver is nil in production; tests may observe Roots during node cert verify.
var nodeVerifyRootsObserver func(roots *x509.CertPool)

// probeCandidateOrderObserver is nil in production; tests may observe successful probe ordering.
var probeCandidateOrderObserver func([]bootstrapAccessPoint)

// nodeProbeTCPConnected is nil in production; tests may observe probe TCP dials before TLS.
var nodeProbeTCPConnected func(net.Conn)

// nodeProbeTCPConnectedAddr is nil in production; tests may observe probe dial targets.
var nodeProbeTCPConnectedAddr func(dialAddr string)

// probeBatchStarted is nil in production; tests may observe when access-point probing begins.
var probeBatchStarted func(time.Time)

// probeConnectionClosing is nil in production; tests may observe probe conn close before return.
var probeConnectionClosing func()

// probeInFlight counts active access-point probes (test diagnostics).
var probeInFlight int32

var tunnelSnap *tunnelSnapshot

// engineLogWriter defaults to stderr; tests may redirect.
var engineLogWriter io.Writer = os.Stderr

var sessionInstanceID string
var sessionKey string
var sessionCertSerial string
var bootstrapListAt time.Time

// bootstrapHTTPRequestObserver is nil in production; tests may count bootstrap HTTP calls.
var bootstrapHTTPRequestObserver func()

type engineLogLine struct {
	Time       string `json:"time,omitempty"`
	Level      string `json:"level,omitempty"`
	Msg        string `json:"msg,omitempty"`
	InstanceID string `json:"instanceId,omitempty"`
	NodeHost   string `json:"nodeHost,omitempty"`
	LocalPort  int    `json:"localPort,omitempty"`
	NodePort   int    `json:"nodePort,omitempty"`
	Code       int    `json:"code,omitempty"`
	RttMs      int    `json:"rttMs,omitempty"`
}

func emitEngineLog(line engineLogLine) {
	if line.Time == "" {
		line.Time = time.Now().UTC().Format(time.RFC3339Nano)
	}
	b, err := json.Marshal(line)
	if err != nil {
		return
	}
	w := engineLogWriter
	if w == nil {
		w = os.Stderr
	}
	_, _ = w.Write(append(b, '\n'))
}

type firstWriteLogger struct {
	net.Conn
	once   sync.Once
	notify func()
}

func (c *firstWriteLogger) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	if n > 0 && c.notify != nil {
		c.once.Do(c.notify)
	}
	return n, err
}

var (
	mu             sync.Mutex
	forwardMu      sync.Mutex
	state          int
	listeners             []net.Listener
	ruleLocalPorts        []int
	configuredPortRemap   map[int]int // bootstrap localPort → actual 127.0.0.1 port when auto-change (P902)
	activeConns           []net.Conn

	suppressListenerExit int32

	localCertOnce sync.Once
	localCert     tls.Certificate
	localCertErr  error
)

func sessionURLAllowed(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Path != "/v1/session" {
		return false
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	host := u.Hostname()
	if strings.TrimSpace(host) == "" {
		return false
	}
	if !sessionSchemeAllowed(u.Scheme, host) {
		return false
	}
	return true
}

func bootstrapPlatform() string {
	switch runtime.GOOS {
	case "windows":
		return "windows"
	case "android":
		return "android"
	case "darwin":
		return "ios"
	default:
		return "windows"
	}
}

func sdkVersionSent() string {
	if Version == "" {
		return "0.0.0"
	}
	return Version
}

// bootstrapRoundTripper is production nil (system roots; bootstrap HTTP ignores env proxy).
var bootstrapRoundTripper http.RoundTripper

// bootstrapDialContext is production nil; tests may redirect dials to local stubs.
var bootstrapDialContext func(ctx context.Context, network, addr string) (net.Conn, error)

// testHookMu guards test-only dial/transport overrides (race-safe teardown under -race).
var testHookMu sync.RWMutex

func bootstrapIgnoreProxy(*http.Request) (*url.URL, error) {
	return nil, nil
}

func bootstrapTransport() http.RoundTripper {
	testHookMu.RLock()
	rt := bootstrapRoundTripper
	dial := bootstrapDialContext
	testHookMu.RUnlock()
	if rt != nil {
		if tr, ok := rt.(*http.Transport); ok {
			cloned := tr.Clone()
			cloned.Proxy = bootstrapIgnoreProxy
			if dial != nil {
				cloned.DialContext = dial
			}
			return cloned
		}
		return rt
	}
	tr := &http.Transport{
		Proxy:                   bootstrapIgnoreProxy,
		TLSHandshakeTimeout:     10 * time.Second,
		ResponseHeaderTimeout:   10 * time.Second,
	}
	if dial != nil {
		tr.DialContext = dial
	}
	return tr
}

// maxBootstrapResponseBytes caps POST /v1/session JSON (PEM fields).
const maxBootstrapResponseBytes = 4 << 20

func bootstrapHTTPClient() *http.Client {
	return &http.Client{
		Transport: bootstrapTransport(),
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

const initPhaseBudget = 8 * time.Second
const probePerAccessBudget = 2 * time.Second

// probeOrderTimeBucket groups probe durations so scheduler jitter does not reorder
// concurrent probes (P801: same effective latency keeps accessPoints order). Separate
// buckets still rank by speed (P802: ~500ms handshake delay stays behind fast node).
const probeOrderTimeBucket = 64 * time.Millisecond
const probeMaxConcurrent = 4
const relayConnectionBudget = 6 * time.Second
const dialAddrCooldownDuration = 30 * time.Second
const bootstrapListMaxAge = 30 * time.Second
const acceptRefreshBudget = 5 * time.Second

var (
	dialAddrCooldownMu    sync.Mutex
	dialAddrCooldownUntil = map[string]time.Time{}
)

func loopbackServerCert() (tls.Certificate, error) {
	localCertOnce.Do(func() {
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			localCertErr = err
			return
		}
		tmpl := &x509.Certificate{
			SerialNumber: big.NewInt(1),
			Subject:      pkix.Name{CommonName: "127.0.0.1"},
			IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
			NotBefore:    time.Now().Add(-time.Hour),
			NotAfter:     time.Now().Add(24 * time.Hour),
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
		if err != nil {
			localCertErr = err
			return
		}
		certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
		keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
		localCert, localCertErr = tls.X509KeyPair(certPEM, keyPEM)
	})
	return localCert, localCertErr
}

func closeActiveConns() {
	forwardMu.Lock()
	defer forwardMu.Unlock()
	for _, c := range activeConns {
		_ = c.Close()
	}
	activeConns = nil
}

func closeListeners() {
	atomic.AddInt32(&suppressListenerExit, 1)
	defer atomic.AddInt32(&suppressListenerExit, -1)
	closeRelayLocalConns()
	closeActiveConns()
	closeUDPListeners()
	for _, ln := range listeners {
		_ = ln.Close()
	}
	listeners = nil
	ruleLocalPorts = nil
	configuredPortRemap = nil
	clearAllPlayerAddr()
	tunnelSnap = nil
}

func onListenerAcceptFailed() {
	if atomic.LoadInt32(&suppressListenerExit) > 0 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if state != 150 {
		return
	}
	closeActiveConns()
	for _, ln := range listeners {
		_ = ln.Close()
	}
	closeUDPListeners()
	listeners = nil
	ruleLocalPorts = nil
	configuredPortRemap = nil
	clearAllPlayerAddr()
	tunnelSnap = nil
	state = 2
}

func trackConn(c net.Conn) {
	forwardMu.Lock()
	activeConns = append(activeConns, c)
	forwardMu.Unlock()
}

func untrackConn(c net.Conn) {
	clearPlayerAddrForConn(c)
	forwardMu.Lock()
	for i, x := range activeConns {
		if x == c {
			activeConns = append(activeConns[:i], activeConns[i+1:]...)
			break
		}
	}
	forwardMu.Unlock()
}

func acceptLoopHTTP(ln net.Listener) {
	srv := &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		ConnState: func(c net.Conn, s http.ConnState) {
			switch s {
			case http.StateNew:
				trackConn(c)
			case http.StateClosed, http.StateHijacked:
				untrackConn(c)
			}
		},
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
	}
	_ = srv.Serve(ln)
}

func acceptLoopRelay(tcpLn net.Listener, tlsCfg *tls.Config, localPort int) {
	for {
		raw, err := tcpLn.Accept()
		if err != nil {
			onListenerAcceptFailed()
			return
		}
		go func(raw net.Conn) {
			_ = raw.SetDeadline(time.Now().Add(10 * time.Second))
			tlsConn := tls.Server(raw, tlsCfg)
			if err := tlsConn.Handshake(); err != nil {
				_ = raw.Close()
				return
			}
			_ = raw.SetDeadline(time.Time{})
			trackRelayLocal(tlsConn)
			defer untrackRelayLocal(tlsConn)
			trackConn(tlsConn)
			defer untrackConn(tlsConn)
			relayLocalConnection(tlsConn, localPort)
		}(raw)
	}
}

func parseBootstrapSession(clientCertPEM, clientKeyPEM, serverCaPEM string) (tls.Certificate, *x509.CertPool, bool) {
	if clientCertPEM == "" || clientKeyPEM == "" || serverCaPEM == "" {
		return tls.Certificate{}, nil, false
	}
	if !clientKeyPEMValid(clientKeyPEM) {
		return tls.Certificate{}, nil, false
	}
	if !clientCertPEMValid(clientCertPEM) {
		return tls.Certificate{}, nil, false
	}
	if !serverCaPEMValid(serverCaPEM) {
		return tls.Certificate{}, nil, false
	}
	cert, err := tls.X509KeyPair([]byte(clientCertPEM), []byte(clientKeyPEM))
	if err != nil {
		return tls.Certificate{}, nil, false
	}
	pool, ok := serverTrustRootsFromPEM(serverCaPEM)
	if !ok {
		return tls.Certificate{}, nil, false
	}
	return cert, pool, true
}

func serverTrustRootsFromPEM(serverCaPEM string) (*x509.CertPool, bool) {
	if !serverCaPEMValid(serverCaPEM) {
		return nil, false
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(serverCaPEM)) {
		return nil, false
	}
	return pool, true
}

func clientKeyPEMValid(pemStr string) bool {
	block, rest := pem.Decode([]byte(pemStr))
	if block == nil || len(rest) != 0 {
		return false
	}
	switch block.Type {
	case "PRIVATE KEY", "RSA PRIVATE KEY", "EC PRIVATE KEY":
		return true
	default:
		return false
	}
}

func clientCertPEMValid(pemStr string) bool {
	block, rest := pem.Decode([]byte(pemStr))
	if block == nil || len(rest) != 0 {
		return false
	}
	return block.Type == "CERTIFICATE"
}

func serverCaPEMValid(pemStr string) bool {
	block, rest := pem.Decode([]byte(pemStr))
	if block == nil || len(rest) != 0 {
		return false
	}
	return block.Type == "CERTIFICATE"
}

func nodeDialAddress(dialAddr string, nodePort int) string {
	return net.JoinHostPort(dialAddr, strconv.Itoa(nodePort))
}

func markDialAddrCooldown(dialAddr string) {
	key := strings.TrimSpace(dialAddr)
	if key == "" {
		return
	}
	dialAddrCooldownMu.Lock()
	dialAddrCooldownUntil[key] = time.Now().Add(dialAddrCooldownDuration)
	dialAddrCooldownMu.Unlock()
}

func dialAddrInCooldown(dialAddr string) bool {
	key := strings.TrimSpace(dialAddr)
	if key == "" {
		return false
	}
	dialAddrCooldownMu.Lock()
	defer dialAddrCooldownMu.Unlock()
	until, ok := dialAddrCooldownUntil[key]
	if !ok {
		return false
	}
	if time.Now().After(until) {
		delete(dialAddrCooldownUntil, key)
		return false
	}
	return true
}

func clearDialAddrCooldowns() {
	dialAddrCooldownMu.Lock()
	dialAddrCooldownUntil = map[string]time.Time{}
	dialAddrCooldownMu.Unlock()
}

func allCandidatesInCooldown(snap *tunnelSnapshot) bool {
	if snap == nil {
		return false
	}
	candidates := snap.candidates
	if len(candidates) == 0 {
		candidates = []bootstrapAccessPoint{snap.accessPoint}
	}
	for _, ap := range candidates {
		if !dialAddrInCooldown(ap.DialAddr) {
			return false
		}
	}
	return len(candidates) > 0
}

func mergeAccessPointsAfterRefresh(prev, fresh []bootstrapAccessPoint) []bootstrapAccessPoint {
	byDial := make(map[string]bootstrapAccessPoint, len(fresh))
	orderFresh := make([]bootstrapAccessPoint, 0, len(fresh))
	for _, ap := range fresh {
		if _, ok := byDial[ap.DialAddr]; !ok {
			orderFresh = append(orderFresh, ap)
		}
		byDial[ap.DialAddr] = ap
	}
	out := make([]bootstrapAccessPoint, 0, len(orderFresh))
	seen := make(map[string]bool, len(orderFresh))
	for _, ap := range prev {
		if updated, ok := byDial[ap.DialAddr]; ok {
			out = append(out, updated)
			seen[ap.DialAddr] = true
		}
	}
	for _, ap := range orderFresh {
		if !seen[ap.DialAddr] {
			out = append(out, ap)
		}
	}
	return out
}

func refreshBootstrapForAccept(ctx context.Context) {
	mu.Lock()
	instance := sessionInstanceID
	key := sessionKey
	mu.Unlock()
	if instance == "" || key == "" {
		return
	}
	reqCtx, cancel := context.WithTimeout(ctx, acceptRefreshBudget)
	defer cancel()
	code, rules, accessPoints, clientCert, serverRoots, certSerial := requestBootstrap(reqCtx, instance, key)
	if code != 150 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if tunnelSnap == nil {
		return
	}
	if certSerial != "" {
		sessionCertSerial = certSerial
	}
	for _, rule := range rules {
		tunnelSnap.rulesByLocal[rule.LocalPort] = rule
	}
	tunnelSnap.candidates = mergeAccessPointsAfterRefresh(tunnelSnap.candidates, accessPoints)
	if len(tunnelSnap.candidates) > 0 {
		tunnelSnap.accessPoint = tunnelSnap.candidates[0]
	}
	tunnelSnap.clientCert = clientCert
	tunnelSnap.serverRoots = serverRoots
	bootstrapListAt = time.Now()
}

func dialNode(ctx context.Context, snap *tunnelSnapshot, nodePort int) (net.Conn, error) {
	return dialNodeAccessPoint(ctx, snap, snap.accessPoint, nodePort)
}

func dialNodeAccessPoint(ctx context.Context, snap *tunnelSnapshot, ap bootstrapAccessPoint, nodePort int) (net.Conn, error) {
	addr := nodeDialAddress(ap.DialAddr, nodePort)
	testHookMu.RLock()
	dial := tunnelDialContext
	testHookMu.RUnlock()
	if dial != nil {
		return dial(ctx, "tcp", addr)
	}
	d := &net.Dialer{}
	raw, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	if nodeProbeTCPConnected != nil {
		nodeProbeTCPConnected(raw)
	}
	if nodeProbeTCPConnectedAddr != nil {
		nodeProbeTCPConnectedAddr(ap.DialAddr)
	}
	tlsConn := tls.Client(raw, nodeTLSConfig(snap, ap))
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		_ = raw.Close()
		return nil, err
	}
	return tlsConn, nil
}

func dialNodeRelay(ctx context.Context, snap *tunnelSnapshot, nodePort int) (net.Conn, bootstrapAccessPoint, error) {
	candidates := snap.candidates
	if len(candidates) == 0 {
		candidates = []bootstrapAccessPoint{snap.accessPoint}
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(relayConnectionBudget)
	}
	var lastErr error
	for _, ap := range candidates {
		if dialAddrInCooldown(ap.DialAddr) {
			lastErr = errors.New("dial address in cooldown")
			continue
		}
		remain := time.Until(deadline)
		if remain <= 0 {
			break
		}
		perDial := probePerAccessBudget
		if remain < perDial {
			perDial = remain
		}
		dctx, cancel := context.WithTimeout(ctx, perDial)
		conn, err := dialNodeAccessPoint(dctx, snap, ap, nodePort)
		cancel()
		if err == nil {
			return conn, ap, nil
		}
		markDialAddrCooldown(ap.DialAddr)
		lastErr = err
	}
	if lastErr == nil {
		lastErr = context.DeadlineExceeded
	}
	return nil, bootstrapAccessPoint{}, lastErr
}

func nodeTLSConfig(snap *tunnelSnapshot, ap bootstrapAccessPoint) *tls.Config {
	roots := snap.serverRoots
	host := ap.Host
	return &tls.Config{
		Certificates:       []tls.Certificate{snap.clientCert},
		ServerName:         host,
		InsecureSkipVerify: true,
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("no peer certificate")
			}
			return verifyNodeLeaf(cs.PeerCertificates[0], host, roots, cs.PeerCertificates)
		},
	}
}

func verifyNodeCertChain(peer []*x509.Certificate, roots *x509.CertPool) error {
	if nodeVerifyRootsObserver != nil {
		nodeVerifyRootsObserver(roots)
	}
	if len(peer) == 0 {
		return errors.New("no peer certificate")
	}
	leaf := peer[0]
	intermediates := x509.NewCertPool()
	for _, c := range peer[1:] {
		intermediates.AddCert(c)
	}
	verifyAt := time.Now()
	if leaf.NotBefore.After(verifyAt) {
		verifyAt = leaf.NotBefore
	}
	if leaf.NotAfter.Before(verifyAt) {
		verifyAt = leaf.NotAfter
	}
	_, err := leaf.Verify(x509.VerifyOptions{
		Roots:         roots,
		Intermediates: intermediates,
		CurrentTime:   verifyAt,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
	return err
}

func verifyNodeLeaf(leaf *x509.Certificate, host string, roots *x509.CertPool, peer []*x509.Certificate) error {
	if err := verifyNodeCertChain(peer, roots); err != nil {
		return err
	}
	now := time.Now()
	if !certHasHostDNS(leaf, host) {
		return errors.New("server certificate SAN missing host")
	}
	if !certNotBeforeAccepted(leaf, now) {
		return errors.New("server certificate not yet valid")
	}
	if !certNotAfterAccepted(leaf, now) {
		return errors.New("server certificate expired")
	}
	return nil
}

func certSPKIHex(c *x509.Certificate) string {
	sum := sha256.Sum256(c.RawSubjectPublicKeyInfo)
	return hex.EncodeToString(sum[:])
}

func certHasHostDNS(c *x509.Certificate, host string) bool {
	want := strings.ToLower(strings.TrimSpace(host))
	if want == "" {
		return false
	}
	for _, name := range c.DNSNames {
		if strings.ToLower(strings.TrimSpace(name)) == want {
			return true
		}
	}
	return false
}

func certNotBeforeAccepted(c *x509.Certificate, now time.Time) bool {
	return !c.NotBefore.After(now.Add(120 * time.Second))
}

func certNotAfterAccepted(c *x509.Certificate, now time.Time) bool {
	return !c.NotAfter.Before(now.Add(-120 * time.Second))
}

func probePortForRules(rules []bootstrapRule) (int, bool) {
	if len(rules) == 0 {
		return 0, false
	}
	sorted := append([]bootstrapRule(nil), rules...)
	sort.Slice(sorted, func(i, j int) bool {
		return strings.Compare(sorted[i].ID, sorted[j].ID) < 0
	})
	return sorted[0].NodePort, true
}

func probeAccessPoint(ctx context.Context, ap bootstrapAccessPoint, nodePort int, clientCert tls.Certificate, roots *x509.CertPool) bool {
	want := strings.ToLower(strings.TrimSpace(ap.SpkiSha256))
	if len(want) != 64 {
		return false
	}
	snap := &tunnelSnapshot{
		accessPoint: ap,
		clientCert:  clientCert,
		serverRoots: roots,
	}
	probeCtx, cancel := context.WithTimeout(ctx, probePerAccessBudget)
	defer cancel()
	conn, err := dialNode(probeCtx, snap, nodePort)
	if err != nil {
		return false
	}
	defer conn.Close()
	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		return false
	}
	peer := tlsConn.ConnectionState().PeerCertificates
	if len(peer) == 0 {
		return false
	}
	if err := verifyNodeLeaf(peer[0], ap.Host, roots, peer); err != nil {
		return false
	}
	if strings.ToLower(certSPKIHex(peer[0])) != want {
		return false
	}
	if probeConnectionClosing != nil {
		probeConnectionClosing()
	}
	return true
}

type probeCandidate struct {
	ap      bootstrapAccessPoint
	elapsed time.Duration
	ordinal int
}

func probeAccessPoints(ctx context.Context, rules []bootstrapRule, accessPoints []bootstrapAccessPoint, clientCert tls.Certificate, roots *x509.CertPool) ([]bootstrapAccessPoint, bool) {
	nodePort, ok := probePortForRules(rules)
	if !ok || len(accessPoints) == 0 {
		return nil, false
	}
	if probeBatchStarted != nil {
		probeBatchStarted(time.Now())
	}
	candidates := make([]probeCandidate, 0, len(accessPoints))
	for offset := 0; offset < len(accessPoints); offset += probeMaxConcurrent {
		end := offset + probeMaxConcurrent
		if end > len(accessPoints) {
			end = len(accessPoints)
		}
		type probeResult struct {
			candidate probeCandidate
			ok        bool
		}
		batch := accessPoints[offset:end]
		results := make([]probeResult, len(batch))
		sem := make(chan struct{}, probeMaxConcurrent)
		var wg sync.WaitGroup
		for j, ap := range batch {
			wg.Add(1)
			ordinal := offset + j
			go func(j int, ordinal int, ap bootstrapAccessPoint) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				atomic.AddInt32(&probeInFlight, 1)
				start := time.Now()
				ok := probeAccessPoint(ctx, ap, nodePort, clientCert, roots)
				atomic.AddInt32(&probeInFlight, -1)
				results[j] = probeResult{
					ok: ok,
					candidate: probeCandidate{
						ap:      ap,
						elapsed: time.Since(start),
						ordinal: ordinal,
					},
				}
			}(j, ordinal, ap)
		}
		wg.Wait()
		for _, r := range results {
			if r.ok {
				candidates = append(candidates, r.candidate)
			}
		}
	}
	if len(candidates) == 0 {
		return nil, false
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		bi := candidates[i].elapsed / probeOrderTimeBucket
		bj := candidates[j].elapsed / probeOrderTimeBucket
		if bi != bj {
			return bi < bj
		}
		return candidates[i].ordinal < candidates[j].ordinal
	})
	ordered := make([]bootstrapAccessPoint, len(candidates))
	for i, c := range candidates {
		ordered[i] = c.ap
	}
	if probeCandidateOrderObserver != nil {
		probeCandidateOrderObserver(ordered)
	}
	return ordered, true
}

func relayLocalConnection(local net.Conn, localPort int) {
	mu.Lock()
	snap := tunnelSnap
	if snap == nil {
		mu.Unlock()
		return
	}
	rule, ok := snap.rulesByLocal[localPort]
	acceptRefreshed := false
	age := time.Since(bootstrapListAt)
	cooled := allCandidatesInCooldown(snap)
	mu.Unlock()
	if !ok {
		return
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(relayConnectionBudget-25*time.Millisecond))
	defer cancel()
	if !acceptRefreshed && (age > bootstrapListMaxAge || cooled) {
		acceptRefreshed = true
		refreshBootstrapForAccept(ctx)
	}
	mu.Lock()
	snap = tunnelSnap
	mu.Unlock()
	if snap == nil {
		_ = local.Close()
		return
	}
	remote, relayAP, err := dialNodeRelay(ctx, snap, rule.NodePort)
	if err != nil {
		_ = local.Close()
		return
	}
	playerAddr, remote := peelNodeProxyV1(remote)
	if playerAddr.IsValid() {
		registerPlayerAddrForConn(local, playerAddr)
	}
	trackConn(remote)
	defer untrackConn(remote)
	remote = &firstWriteLogger{Conn: remote, notify: func() {
		emitEngineLog(engineLogLine{
			Level:      "info",
			Msg:        "forward",
			InstanceID: sessionInstanceID,
			NodeHost:   relayAP.Host,
			LocalPort:  localPort,
			NodePort:   rule.NodePort,
		})
	}}
	// Relay copies are intentionally without per-direction idle deadlines (long game TCP sessions).
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(remote, local)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(local, remote)
	}()
	wg.Wait()
	_ = remote.Close()
	_ = local.Close()
}

func bindLocalPorts(rules []bootstrapRule, accessPoints []bootstrapAccessPoint, clientCert tls.Certificate, serverRoots *x509.CertPool) int {
	closeListeners()
	cert, err := loopbackServerCert()
	if err != nil {
		return 2
	}
	tlsCfg := &tls.Config{Certificates: []tls.Certificate{cert}}
	tunnelReady := len(accessPoints) > 0 && len(clientCert.Certificate) > 0 && serverRoots != nil
	sorted := append([]bootstrapRule(nil), rules...)
	sort.Slice(sorted, func(i, j int) bool {
		return strings.Compare(sorted[i].ID, sorted[j].ID) > 0
	})
	ports := make([]int, 0, len(sorted))
	opened := make([]net.Listener, 0, len(sorted))
	rulesByLocal := make(map[int]bootstrapRule, len(sorted))
	for _, rule := range sorted {
		configured := rule.LocalPort
		lp := configured
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(lp))
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			if !AutoChangeLocalPort() {
				for _, o := range opened {
					_ = o.Close()
				}
				return 2
			}
			ln, err = net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				for _, o := range opened {
					_ = o.Close()
				}
				return 2
			}
			if tcp, ok := ln.Addr().(*net.TCPAddr); ok {
				lp = tcp.Port
			} else {
				_, portStr, splitErr := net.SplitHostPort(ln.Addr().String())
				if splitErr != nil {
					_ = ln.Close()
					for _, o := range opened {
						_ = o.Close()
					}
					return 2
				}
				lp, err = strconv.Atoi(portStr)
				if err != nil {
					_ = ln.Close()
					for _, o := range opened {
						_ = o.Close()
					}
					return 2
				}
			}
			if configuredPortRemap == nil {
				configuredPortRemap = make(map[int]int, len(sorted))
			}
			configuredPortRemap[configured] = lp
		}
		rulesByLocal[lp] = rule
		if tunnelReady {
			cfg := tlsCfg.Clone()
			go acceptLoopRelay(ln, cfg, lp)
			opened = append(opened, ln)
		} else {
			tlLn := tls.NewListener(ln, tlsCfg)
			go acceptLoopHTTP(tlLn)
			opened = append(opened, tlLn)
		}
		ports = append(ports, lp)
	}
	listeners = opened
	ruleLocalPorts = ports
	if tunnelReady {
		tunnelSnap = &tunnelSnapshot{
			rulesByLocal: rulesByLocal,
			accessPoint:  accessPoints[0],
			candidates:   append([]bootstrapAccessPoint(nil), accessPoints...),
			clientCert:   clientCert,
			serverRoots:  serverRoots,
		}
	}
	okUDP, udpRules := bindLocalUDPPorts(rules, tunnelReady)
	if !okUDP {
		closeListeners()
		return 2
	}
	if tunnelSnap != nil {
		tunnelSnap.rulesByLocalUDP = udpRules
	}
	return 150
}

func requestBootstrap(ctx context.Context, instance, key string) (code int, rules []bootstrapRule, accessPoints []bootstrapAccessPoint, clientCert tls.Certificate, serverRoots *x509.CertPool, certSerial string) {
	deviceID, err := bootstrapDeviceID()
	if err != nil {
		return 170, nil, nil, tls.Certificate{}, nil, ""
	}
	ver := sdkVersionSent()
	payload := struct {
		InstanceID string `json:"instanceId"`
		Key        string `json:"key"`
		SDKVersion string `json:"sdkVersion"`
		Platform   string `json:"platform"`
		DeviceID   string `json:"deviceId,omitempty"`
	}{
		InstanceID: instance,
		Key:        key,
		SDKVersion: ver,
		Platform:   bootstrapPlatform(),
		DeviceID:   deviceID,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, nil, tls.Certificate{}, nil, ""
	}

	testHookMu.RLock()
	sessionURL := SessionURL
	testHookMu.RUnlock()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sessionURL, bytes.NewReader(body))
	if err != nil {
		return 0, nil, nil, tls.Certificate{}, nil, ""
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := bootstrapHTTPClient().Do(req)
	if err != nil {
		return 0, nil, nil, tls.Certificate{}, nil, ""
	}
	if bootstrapHTTPRequestObserver != nil {
		bootstrapHTTPRequestObserver()
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, nil, nil, tls.Certificate{}, nil, ""
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBootstrapResponseBytes+1))
	if err != nil {
		return 0, nil, nil, tls.Certificate{}, nil, ""
	}
	if int64(len(raw)) > maxBootstrapResponseBytes {
		return 0, nil, nil, tls.Certificate{}, nil, ""
	}
	var parsed struct {
		Code          int                    `json:"code"`
		Rules         []bootstrapRule        `json:"rules"`
		AccessPoints  []bootstrapAccessPoint `json:"accessPoints"`
		ClientCertPem string                 `json:"clientCertPem"`
		ClientKeyPem  string                 `json:"clientKeyPem"`
		ServerCaPem   string                 `json:"serverCaPem"`
		CertSerial    string                 `json:"certSerial"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return 0, nil, nil, tls.Certificate{}, nil, ""
	}
	serial := strings.TrimSpace(strings.ToLower(parsed.CertSerial))
	switch parsed.Code {
	case 170, 0:
		return parsed.Code, nil, nil, tls.Certificate{}, nil, ""
	case 150:
		if len(parsed.Rules) == 0 || len(parsed.AccessPoints) == 0 {
			return 0, nil, nil, tls.Certificate{}, nil, ""
		}
		hasTunnelPEM := parsed.ClientCertPem != "" || parsed.ClientKeyPem != "" || parsed.ServerCaPem != ""
		if hasTunnelPEM {
			cert, pool, ok := parseBootstrapSession(parsed.ClientCertPem, parsed.ClientKeyPem, parsed.ServerCaPem)
			if !ok {
				return 0, nil, nil, tls.Certificate{}, nil, ""
			}
			return 150, parsed.Rules, parsed.AccessPoints, cert, pool, serial
		}
		return 150, parsed.Rules, parsed.AccessPoints, tls.Certificate{}, nil, serial
	default:
		return 0, nil, nil, tls.Certificate{}, nil, ""
	}
}

func finishInit(code int) {
	switch code {
	case 150:
		state = 150
	case 0, 170:
		state = 0
	case 2:
		state = 2
	}
}

// Init starts or refreshes the SDK session. See §12 for return codes.
func Init(instance, key string) int {
	if instance == "" || key == "" {
		return 170
	}
	testHookMu.RLock()
	sessionURL := SessionURL
	testHookMu.RUnlock()
	if !sessionURLAllowed(sessionURL) {
		return 2
	}

	mu.Lock()
	defer mu.Unlock()

	if state == 150 {
		scheduleSessionRelease(sessionInstanceID, sessionKey, sessionCertSerial, sessionURL)
		closeListeners()
	}

	initCtx, initCancel := context.WithTimeout(context.Background(), initPhaseBudget)
	defer initCancel()

	code, rules, accessPoints, clientCert, serverRoots, certSerial := requestBootstrap(initCtx, instance, key)
	if code == 150 {
		bindAccessPoints := accessPoints
		tunnelReady := len(clientCert.Certificate) > 0 && serverRoots != nil
		if tunnelReady {
			ordered, ok := probeAccessPoints(initCtx, rules, accessPoints, clientCert, serverRoots)
			if !ok {
				closeListeners()
				finishInit(0)
				return 0
			}
			bindAccessPoints = ordered
		}
		bindCode := bindLocalPorts(rules, bindAccessPoints, clientCert, serverRoots)
		if bindCode != 150 {
			finishInit(2)
			return 2
		}
		sessionInstanceID = instance
		sessionKey = key
		sessionCertSerial = certSerial
		bootstrapListAt = time.Now()
		emitEngineLog(engineLogLine{
			Level:      "info",
			Msg:        "listen",
			InstanceID: instance,
			Code:       150,
		})
		finishInit(150)
		return 150
	}
	closeListeners()
	sessionInstanceID = ""
	sessionKey = ""
	sessionCertSerial = ""
	finishInit(code)
	return code
}

// Stop shuts down listeners and connections.
func Stop() int {
	mu.Lock()
	testHookMu.RLock()
	releaseURL := SessionURL
	testHookMu.RUnlock()
	inst, key, serial := sessionInstanceID, sessionKey, sessionCertSerial
	closeListeners()
	sessionInstanceID = ""
	sessionKey = ""
	sessionCertSerial = ""
	state = 1
	mu.Unlock()
	scheduleSessionRelease(inst, key, serial, releaseURL)
	return 1
}

// State returns the engine state (0, 1, 2, or 150).
func State() int {
	mu.Lock()
	defer mu.Unlock()
	return state
}

// LocalPort returns the local listen port for rule index, or 0.
func LocalPort(index int) int {
	mu.Lock()
	defer mu.Unlock()
	if state != 150 || index < 0 || index >= len(ruleLocalPorts) {
		return 0
	}
	return ruleLocalPorts[index]
}
