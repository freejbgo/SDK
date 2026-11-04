package sdkcore

import (
	"net/url"
	"strings"
	"sync"
)

// SessionURL and Version are set at link time (-ldflags -X).
var (
	SessionURL string
	Version    string
)

var (
	mu    sync.Mutex
	state int
)

func sessionURLAllowed(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "https" {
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

// Init starts or refreshes the SDK session. See §12 for return codes.
func Init(instance, key string) int {
	if instance == "" || key == "" {
		return 170
	}
	if !sessionURLAllowed(SessionURL) {
		return 2
	}
	return 0
}

// Stop shuts down listeners and connections.
func Stop() int {
	mu.Lock()
	defer mu.Unlock()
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
	if state != 150 || index < 0 {
		return 0
	}
	return 0
}
