// Package auth implements email validation for customer registration and login.
package auth

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// NormalizeEmail applies registration rules: ASCII, trim, lowercase, one @.
func NormalizeEmail(raw string) (string, error) {
	email := strings.TrimSpace(raw)
	if email == "" {
		return "", fmt.Errorf("empty email")
	}
	if !utf8.ValidString(email) {
		return "", fmt.Errorf("invalid email")
	}
	for _, r := range email {
		if r > 127 {
			return "", fmt.Errorf("invalid email")
		}
	}
	email = strings.ToLower(email)
	if len(email) < 3 || len(email) > 254 {
		return "", fmt.Errorf("invalid email")
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("invalid email")
	}
	return email, nil
}
