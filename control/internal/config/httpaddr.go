package config

import (
	"fmt"
	"os"
)

const defaultHTTPAddr = "127.0.0.1:8080"

// HTTPAddr returns the listen address for the control HTTP server.
func HTTPAddr() (string, error) {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		return defaultHTTPAddr, nil
	}
	switch addr {
	case "0.0.0.0:8080", ":8080":
		return "", fmt.Errorf("HTTP_ADDR must be %s", defaultHTTPAddr)
	}
	return addr, nil
}
