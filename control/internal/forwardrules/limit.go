// Package forwardrules holds shared constants for instance forwarding rules.
package forwardrules

// MaxGlobalRules is the platform-wide cap on forward_rules rows (all instances; inactive rules count).
// Keep node-agent/internal/align.MaxGlobalRules in sync.
const MaxGlobalRules = 256