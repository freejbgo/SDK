// Package forwardrules holds shared constants for instance forwarding rules.
package forwardrules

// NodePortMin and NodePortMax bound the global player-facing listen port pool.
// MaxGlobalRules must not exceed (NodePortMax - NodePortMin + 1).
const (
	NodePortMin    = 20000
	NodePortMax    = 71199 // 20000..71199 → 51200 ports
	MaxGlobalRules = 51200
)

// NodePortOK reports whether p is in the forward listen port range.
func NodePortOK(p int) bool {
	return p >= NodePortMin && p <= NodePortMax
}