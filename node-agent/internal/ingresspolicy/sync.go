// Package ingresspolicy applies node_ingress IP policy on the node host (Linux).
package ingresspolicy

// PortPolicy is one port-scoped ingress policy group.
type PortPolicy struct {
	Ports   []int
	Mode    string
	Entries []string
}

// Sync applies policy from control heartbeat. ports are GOST listen ports (whitelist only).
func Sync(mode string, entries []string, ports []int) error {
	return syncPlatform(mode, entries, ports)
}

// SyncPortPolicies applies per-port policies (shared nodes, per-instance overrides).
func SyncPortPolicies(groups []PortPolicy) error {
	return syncPortPolicies(groups)
}