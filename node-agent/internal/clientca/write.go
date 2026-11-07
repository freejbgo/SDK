// Package clientca writes per-instance client CA files for gost TLS listeners.
package clientca

import (
	"fmt"
	"os"

	"shield/node-agent/internal/shieldpaths"
)

// WriteInstance writes clientCaPem for instanceID when content changed or file missing.
func WriteInstance(instanceID, pem string) error {
	if instanceID == "" {
		return fmt.Errorf("empty instance id")
	}
	dir := shieldpaths.ClientCADir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := shieldpaths.ClientCAPath(instanceID)
	if raw, err := os.ReadFile(path); err == nil && string(raw) == pem {
		return nil
	}
	return os.WriteFile(path, []byte(pem), 0o644)
}
