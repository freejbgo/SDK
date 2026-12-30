package auth

import (
	"errors"
	"strings"
)

// NormalizeLoginName trims, lowercases, and validates a console login name.
// Allowed: ASCII letters, digits, underscore; length 3–32.
func NormalizeLoginName(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	s = strings.ToLower(s)
	if len(s) < 3 || len(s) > 32 {
		return "", errors.New("invalid login name")
	}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			continue
		}
		return "", errors.New("invalid login name")
	}
	return s, nil
}