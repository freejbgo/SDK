package sdkcore

import (
	"strings"
	"sync/atomic"
)

// InstanceID is link-time default for clinkStart (single-key) integrations:
// -ldflags "-X shield/sdk-core.InstanceID=..."
var InstanceID string

var autoChangeLocalPort int32

// ClinkInit starts a session using compile-time InstanceID (金盾 clinkStart).
// Empty InstanceID is a link-time misconfiguration and returns 2 (not 170).
func ClinkInit(key string) int {
	if strings.TrimSpace(InstanceID) == "" {
		return 2
	}
	return Init(InstanceID, key)
}

// ClinkRunState mirrors dunGetRunState; engine State uses 150 while listening (same as clinkStart success).
func ClinkRunState() int {
	return State()
}

// SetAutoChangeLocalPort toggles local port auto-change (金盾 dunSetAutoChangePort).
// Call before Init/clinkStart. When enabled, bind conflicts pick an ephemeral 127.0.0.1 port (P902).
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

// ResolveListenPort maps the game-configured client port to the actual listen port (金盾 dunGetCurrentTCPPort).
// 金盾文档：无冲突时返回与传入相同的 port。本仓库监听地址固定 127.0.0.1；ip 允许空或 127.*，游戏仍须连 127.0.0.1。
func ResolveListenPort(ip string, port int) int {
	if port <= 0 {
		return 0
	}
	ip = strings.TrimSpace(ip)
	if ip != "" && !strings.HasPrefix(ip, "127.") {
		return 0
	}
	mu.Lock()
	defer mu.Unlock()
	if state != 150 {
		return 0
	}
	if AutoChangeLocalPort() {
		if actual, ok := configuredPortRemap[port]; ok && actual > 0 {
			return actual
		}
	}
	for _, lp := range ruleLocalPorts {
		if lp == port {
			return lp
		}
	}
	return port
}

// ResolveUDPListenPort maps the game-configured UDP client port to the actual listen port (金盾 dunGetCurrentUDPPort).
func ResolveUDPListenPort(ip string, port int) int {
	if port <= 0 {
		return 0
	}
	ip = strings.TrimSpace(ip)
	if ip != "" && !strings.HasPrefix(ip, "127.") {
		return 0
	}
	mu.Lock()
	defer mu.Unlock()
	if state != 150 {
		return 0
	}
	if AutoChangeLocalPort() {
		if actual, ok := configuredUdpPortRemap[port]; ok && actual > 0 {
			return actual
		}
	}
	for _, lp := range ruleLocalUdpPorts {
		if lp == port {
			return lp
		}
	}
	return port
}

// ClientIP returns the proxied player IPv4 address for a connection (金盾 dunGetClientIP).
// conn is the game's socket handle for the accepted local connection; returns 0 when unknown.
func ClientIP(conn uintptr) uint32 {
	if conn == 0 {
		return 0
	}
	return lookupPlayerIPv4(conn)
}
