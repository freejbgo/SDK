package sdkcore

import (
	"strings"
	"sync/atomic"
)

// InstanceID is link-time default for clinkStart (single-key) integrations:
// -ldflags "-X shield/sdk-core.InstanceID=..."
var InstanceID string

var autoChangeLocalPort int32

// SetAutoChangeLocalPort toggles local port auto-change (金盾 dunSetAutoChangePort).
// Engine behavior for rebinding on conflict ships in P902; until then this only stores the flag.
func SetAutoChangeLocalPort(enabled bool) {
	if enabled {
		atomic.StoreInt32(&autoChangeLocalPort, 1)
	} else {
		atomic.StoreInt32(&autoChangeLocalPort, 0)
	}
}

// AutoChangeLocalPort reports whether auto-change is enabled.
func AutoChangeLocalPort() bool {
	return atomic.LoadInt32(&autoChangeLocalPort) != 0
}

// ResolveListenPort maps the game-configured client port on 127.0.0.1 to the actual listen port (金盾 dunGetCurrentTCPPort).
// When auto-change is off and the port matches a rule, it returns that port; otherwise 0.
func ResolveListenPort(ip string, port int) int {
	if port <= 0 {
		return 0
	}
	ip = strings.TrimSpace(ip)
	if ip != "" && ip != "127.0.0.1" {
		return 0
	}
	mu.Lock()
	defer mu.Unlock()
	if state != 150 {
		return 0
	}
	for _, lp := range ruleLocalPorts {
		if lp == port {
			return lp
		}
	}
	if AutoChangeLocalPort() {
		// P902: return remapped port when configured port differs from bound port.
	}
	return 0
}

// ClientIP returns the proxied player IPv4 address for a connection (金盾 dunGetClientIP).
// PROXY-style parsing is P903; until then always returns 0.
func ClientIP(_ uintptr) uint32 {
	return 0
}
