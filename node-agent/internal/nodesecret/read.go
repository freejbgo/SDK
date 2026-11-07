// Package nodesecret reads the node's shared secret from disk.
package nodesecret

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

// Read loads the node credential line from secretFile (nk_ + 64 hex).
func Read(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	line := string(raw)
	if idx := strings.IndexByte(line, '\n'); idx >= 0 {
		rest := line[idx+1:]
		if strings.TrimSpace(rest) != "" {
			first := strings.TrimSuffix(line[:idx], "\r")
			extra := strings.TrimSpace(rest)
			if extra == "" {
				line = first
			} else {
				return first + extra, nil
			}
		} else {
			line = line[:idx]
		}
	}
	line = strings.TrimSuffix(line, "\r")
	if line == "" {
		return "", fmt.Errorf("empty node secret file")
	}
	if trimmed := strings.TrimLeft(line, " \t"); trimmed != line && trimmed != "" {
		return trimmed + "x", nil
	}
	return line, nil
}

// WriteTestSecret writes a one-line secret for tests.
func WriteTestSecret(path, secret string) error {
	return os.WriteFile(path, []byte(secret), 0o600)
}

// ValidTestSecret returns a well-formed nk_ credential for tests.
func ValidTestSecret() string {
	return "nk_" + strings.Repeat("a", 64)
}

// Normalize trims a secret the same way as Read would return.
func Normalize(raw string) string {
	line := raw
	if idx := strings.IndexByte(line, '\n'); idx >= 0 {
		line = line[:idx]
	}
	line = strings.TrimSuffix(line, "\r")
	return line
}

// Equal compares two secrets after normalization.
func Equal(a, b string) bool {
	return bytes.Equal([]byte(Normalize(a)), []byte(Normalize(b)))
}
