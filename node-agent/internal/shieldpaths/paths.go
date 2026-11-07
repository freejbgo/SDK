// Package shieldpaths resolves on-disk paths for node TLS and client CA material.
package shieldpaths

import (
	"os"
	"path/filepath"
)

const (
	defaultServerCert = "/etc/shield/server.crt"
	defaultServerKey  = "/etc/shield/server.key"
	defaultClientCAD  = "/etc/shield/client-ca"
)

// ServerCert returns the node server certificate path.
func ServerCert() string {
	if v := os.Getenv("SHIELD_SERVER_CERT"); v != "" {
		return v
	}
	return defaultServerCert
}

// ServerKey returns the node server private key path.
func ServerKey() string {
	if v := os.Getenv("SHIELD_SERVER_KEY"); v != "" {
		return v
	}
	return defaultServerKey
}

// ClientCADir returns the directory for per-instance client CA files.
func ClientCADir() string {
	if v := os.Getenv("SHIELD_CLIENT_CA_DIR"); v != "" {
		return v
	}
	return defaultClientCAD
}

// ClientCAPath returns the client CA file path for an instance UUID.
func ClientCAPath(instanceID string) string {
	return filepath.Join(ClientCADir(), instanceID+".crt")
}
