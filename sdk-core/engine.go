package sdkcore

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// SessionURL and Version are set at link time (-ldflags -X).
var (
	SessionURL string
	Version    string
)

type bootstrapRule struct {
	ID        string `json:"id"`
	LocalPort int    `json:"localPort"`
	NodePort  int    `json:"nodePort"`
}

var (
	mu             sync.Mutex
	state          int
	listeners      []net.Listener
	ruleLocalPorts []int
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

// bootstrapRoundTripper is production nil (system roots and environment proxy).
var bootstrapRoundTripper http.RoundTripper

// bootstrapDialContext is production nil; tests may redirect dials to local stubs.
var bootstrapDialContext func(ctx context.Context, network, addr string) (net.Conn, error)

func bootstrapTransport() http.RoundTripper {
	if bootstrapRoundTripper != nil {
		if bootstrapDialContext == nil {
			return bootstrapRoundTripper
		}
		if tr, ok := bootstrapRoundTripper.(*http.Transport); ok {
			cloned := tr.Clone()
			cloned.DialContext = bootstrapDialContext
			return cloned
		}
		return bootstrapRoundTripper
	}
	tr := &http.Transport{Proxy: http.ProxyFromEnvironment}
	if bootstrapDialContext != nil {
		tr.DialContext = bootstrapDialContext
	}
	return tr
}

func bootstrapHTTPClient() *http.Client {
	return &http.Client{
		Timeout:   8 * time.Second,
		Transport: bootstrapTransport(),
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func closeListeners() {
	for _, ln := range listeners {
		_ = ln.Close()
	}
	listeners = nil
	ruleLocalPorts = nil
}

func bindLocalPorts(rules []bootstrapRule) int {
	closeListeners()
	sorted := append([]bootstrapRule(nil), rules...)
	sort.Slice(sorted, func(i, j int) bool {
		return strings.Compare(sorted[i].ID, sorted[j].ID) > 0
	})
	ports := make([]int, 0, len(sorted))
	opened := make([]net.Listener, 0, len(sorted))
	for _, rule := range sorted {
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(rule.LocalPort))
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			for _, o := range opened {
				_ = o.Close()
			}
			return 2
		}
		opened = append(opened, ln)
		ports = append(ports, rule.LocalPort)
	}
	listeners = opened
	ruleLocalPorts = ports
	return 150
}

func requestBootstrap(instance, key string) (code int, rules []bootstrapRule) {
	ver := sdkVersionSent()
	body, err := json.Marshal(struct {
		InstanceID string `json:"instanceId"`
		Key        string `json:"key"`
		SDKVersion string `json:"sdkVersion"`
		Platform   string `json:"platform"`
	}{
		InstanceID: instance,
		Key:        key,
		SDKVersion: ver,
		Platform:   bootstrapPlatform(),
	})
	if err != nil {
		return 0, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, SessionURL, bytes.NewReader(body))
	if err != nil {
		return 0, nil
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := bootstrapHTTPClient().Do(req)
	if err != nil {
		return 0, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, nil
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil
	}
	var parsed struct {
		Code         int             `json:"code"`
		Rules        []bootstrapRule `json:"rules"`
		AccessPoints []json.RawMessage `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return 0, nil
	}
	switch parsed.Code {
	case 170, 0:
		return parsed.Code, nil
	case 150:
		if len(parsed.Rules) == 0 || len(parsed.AccessPoints) == 0 {
			return 0, nil
		}
		return 150, parsed.Rules
	default:
		return 0, nil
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
	if !sessionURLAllowed(SessionURL) {
		return 2
	}

	mu.Lock()
	defer mu.Unlock()

	if state == 150 {
		closeListeners()
	}

	code, rules := requestBootstrap(instance, key)
	if code == 150 {
		bindCode := bindLocalPorts(rules)
		if bindCode != 150 {
			finishInit(2)
			return 2
		}
		finishInit(150)
		return 150
	}
	closeListeners()
	finishInit(code)
	return code
}

// Stop shuts down listeners and connections.
func Stop() int {
	mu.Lock()
	defer mu.Unlock()
	closeListeners()
	state = 1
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
