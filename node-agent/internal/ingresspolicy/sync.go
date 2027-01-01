// Package ingresspolicy applies node_ingress IP policy on the node host (Linux).
package ingresspolicy

// Sync applies policy from control heartbeat. ports are GOST listen ports (whitelist only).
func Sync(mode string, entries []string, ports []int) error {
	return syncPlatform(mode, entries, ports)
}