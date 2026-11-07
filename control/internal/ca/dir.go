// Package ca manages PKI material for control, nodes, and SDK sessions.
package ca

import (
	"fmt"
	"os"
	"path/filepath"
)

func Dir() (string, error) {
	dir := os.Getenv("CA_DIR")
	if dir == "" {
		return "", fmt.Errorf("CA_DIR is required")
	}
	return dir, nil
}

func InstancesDir(base string) string {
	return filepath.Join(base, "instances")
}

func EnsureInstancesDir(base string) error {
	return os.MkdirAll(InstancesDir(base), 0o700)
}

func InstanceKeyPath(base string, instanceID string) string {
	return filepath.Join(InstancesDir(base), instanceID+".key")
}

func InstanceCertPath(base string, instanceID string) string {
	return filepath.Join(InstancesDir(base), instanceID+".crt")
}
