package mail

import (
	"context"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Transport holds SMTP connection settings.
type Transport struct {
	Host     string
	Port     int
	User     string
	Password string
}

// Configured reports whether any transport is available (DB or environment).
func Configured() bool {
	t, ok := TransportFromEnv()
	return ok && t.Host != ""
}

// TransportFromEnv reads SHIELD_SMTP_* environment variables.
func TransportFromEnv() (Transport, bool) {
	host := strings.TrimSpace(os.Getenv("SHIELD_SMTP_HOST"))
	if host == "" {
		return Transport{}, false
	}
	port := 587
	if p := strings.TrimSpace(os.Getenv("SHIELD_SMTP_PORT")); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return Transport{}, false
		}
		port = n
	}
	return Transport{
		Host:     host,
		Port:     port,
		User:     os.Getenv("SHIELD_SMTP_USER"),
		Password: os.Getenv("SHIELD_SMTP_PASSWORD"),
	}, true
}

// LoadTransport prefers system_settings SMTP columns, then environment.
func LoadTransport(ctx context.Context, pool *pgxpool.Pool) (Transport, bool) {
	var host, user, pass string
	var port int
	err := pool.QueryRow(ctx, `
		SELECT smtp_host, smtp_port, smtp_user, smtp_password FROM system_settings WHERE id = 1
	`).Scan(&host, &port, &user, &pass)
	if err == nil && strings.TrimSpace(host) != "" {
		if port < 1 || port > 65535 {
			port = 587
		}
		return Transport{
			Host:     strings.TrimSpace(host),
			Port:     port,
			User:     strings.TrimSpace(user),
			Password: pass,
		}, true
	}
	return TransportFromEnv()
}