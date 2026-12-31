// Package forwardrules holds shared constants for instance forwarding rules.
package forwardrules

// NodePortMin and NodePortMax bound the global player-facing listen port pool.
// MaxGlobalRules must not exceed (NodePortMax - NodePortMin + 1). Ports must stay ≤ 65535 (TCP).
const (
	NodePortMin    = 14336 // 14336..65535 → 51200 ports
	NodePortMax    = 65535
	MaxGlobalRules = 51200
)

// NodePortOK reports whether p is in the forward listen port range.
func NodePortOK(p int) bool {
	return p >= NodePortMin && p <= NodePortMax
}