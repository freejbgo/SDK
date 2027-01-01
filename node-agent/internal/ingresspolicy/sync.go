// Package ingresspolicy applies node_ingress IP policy on the node host (Linux).
package ingresspolicy

// Sync applies policy from control heartbeat. No-op when mode is open or unsupported.
func Sync(mode string, entries []string) error {
	return syncPlatform(mode, entries)
}