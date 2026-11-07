// Package config loads control process settings from the environment.
package config

import (
	"fmt"
	"os"
	"strings"
)

const defaultHTTPAddr = "127.0.0.1:8080"

// HTTPAddr returns the listen address for the control HTTP server.
// Per docs/施工报告.md §8, only 127.0.0.1:8080 is allowed; unset or blank uses that default.
func HTTPAddr() (string, error) {
	addr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if addr == "" {
		return defaultHTTPAddr, nil
	}
	if addr != defaultHTTPAddr {
		return "", fmt.Errorf("HTTP_ADDR must be %s", defaultHTTPAddr)
	}
	return defaultHTTPAddr, nil
}
