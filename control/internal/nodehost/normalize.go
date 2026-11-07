// Package nodehost normalizes node hostnames for the control API.
package nodehost

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrInvalid means the node host failed validation.
var ErrInvalid = errors.New("invalid node host")

// Normalize validates and canonicalizes a node host for storage.
func Normalize(ctx context.Context, pool *pgxpool.Pool, raw string) (string, error) {
	_ = ctx
	_ = pool
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ErrInvalid
	}
	if err := rejectForbiddenChars(s); err != nil {
		return "", err
	}
	if strings.Contains(s, ":") {
		if _, err := netip.ParseAddr(s); err != nil {
			return "", ErrInvalid
		}
		return "", ErrInvalid
	}
	if _, err := netip.ParseAddr(s); err == nil {
		return "", ErrInvalid
	}
	return normalizeHostname(s)
}

func rejectForbiddenChars(s string) error {
	for _, r := range s {
		if r <= 0x20 || r == 0x7f {
			return ErrInvalid
		}
		switch r {
		case '/', '\\', '@', '?', '#':
			return ErrInvalid
		}
		if r > 0x7f {
			return ErrInvalid
		}
	}
	return nil
}

func normalizeHostname(s string) (string, error) {
	s = strings.TrimSuffix(s, ".")
	s = strings.ToLower(s)
	if s == "" {
		return "", ErrInvalid
	}
	if _, err := netip.ParseAddr(s); err == nil {
		return "", ErrInvalid
	}
	if s == "localhost" || strings.HasSuffix(s, ".localhost") {
		return "", ErrInvalid
	}
	if strings.Contains(s, "*") {
		return "", ErrInvalid
	}
	if utf8.RuneCountInString(s) > 253 {
		return "", ErrInvalid
	}
	labels := strings.Split(s, ".")
	for _, label := range labels {
		if label == "" {
			return "", ErrInvalid
		}
		if utf8.RuneCountInString(label) > 63 {
			return "", ErrInvalid
		}
		if strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return "", ErrInvalid
		}
		for _, r := range label {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
				continue
			}
			return "", ErrInvalid
		}
	}
	return s, nil
}
