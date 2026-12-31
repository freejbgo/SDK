// Package originhost normalizes customer origin host values on instance rules.
package originhost

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrInvalid means the origin host failed validation.
var ErrInvalid = errors.New("invalid origin host")

// ErrNodeAddress means the origin equals a platform node dial or egress address.
var ErrNodeAddress = errors.New("origin matches node address")

// ErrLookup means node address tables could not be read.
var ErrLookup = errors.New("node address lookup failed")

// Normalize validates and canonicalizes an origin host for storage.
func Normalize(ctx context.Context, pool *pgxpool.Pool, raw string) (string, error) {
	s := strings.TrimSpace(stripOptionalHostPort(raw))
	if s == "" {
		return "", ErrInvalid
	}
	if err := rejectForbiddenChars(s); err != nil {
		return "", err
	}
	if strings.Contains(s, ":") {
		addr, err := netip.ParseAddr(s)
		if err != nil {
			return "", ErrInvalid
		}
		return normalizeIP(ctx, pool, addr)
	}
	if addr, err := netip.ParseAddr(s); err == nil {
		return normalizeIP(ctx, pool, addr)
	}
	return normalizeHostname(ctx, pool, s)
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

func normalizeIP(ctx context.Context, pool *pgxpool.Pool, addr netip.Addr) (string, error) {
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsUnspecified() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsMulticast() {
		return "", ErrInvalid
	}
	canonical := addr.String()
	forbidden, err := isForbiddenNodeAddr(ctx, pool, addr)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrLookup, err)
	}
	if forbidden {
		return "", ErrNodeAddress
	}
	return canonical, nil
}

func normalizeHostname(ctx context.Context, pool *pgxpool.Pool, s string) (string, error) {
	s = strings.TrimSuffix(s, ".")
	s = strings.ToLower(s)
	if s == "" {
		return "", ErrInvalid
	}
	if addr, err := netip.ParseAddr(s); err == nil {
		return normalizeIP(ctx, pool, addr)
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

func isForbiddenNodeAddr(ctx context.Context, pool *pgxpool.Pool, addr netip.Addr) (bool, error) {
	target := addr.Unmap()
	rows, err := pool.Query(ctx, `SELECT host FROM access_nodes`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var host string
		if err := rows.Scan(&host); err != nil {
			return false, err
		}
		parsed, err := netip.ParseAddr(host)
		if err != nil {
			continue
		}
		if parsed.Unmap() == target {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	rows, err = pool.Query(ctx, `
		SELECT host(addr) FROM node_dial_addresses
		UNION ALL
		SELECT host(addr) FROM node_egress_addresses
	`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var lit string
		if err := rows.Scan(&lit); err != nil {
			return false, err
		}
		parsed, err := netip.ParseAddr(lit)
		if err != nil {
			continue
		}
		if parsed.Unmap() == target {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	return false, nil
}

// stripOptionalHostPort accepts "host:port" when there is a single colon (IPv4 or hostname).
func stripOptionalHostPort(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || strings.HasPrefix(s, "[") {
		return s
	}
	if strings.Count(s, ":") != 1 {
		return s
	}
	idx := strings.LastIndex(s, ":")
	host := strings.TrimSpace(s[:idx])
	portStr := strings.TrimSpace(s[idx+1:])
	if host == "" {
		return s
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return s
	}
	for i := 0; i < len(portStr); i++ {
		if portStr[i] < '0' || portStr[i] > '9' {
			return s
		}
	}
	return host
}
