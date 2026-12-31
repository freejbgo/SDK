package httpapi

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/mail"
)

func mailOutboundReady(ctx context.Context, pool *pgxpool.Pool) (smtpFrom, consoleURL string, transport mail.Transport, ok bool) {
	var mailEnabled bool
	err := pool.QueryRow(ctx, `
		SELECT mail_enabled, smtp_from, console_public_url FROM system_settings WHERE id = 1
	`).Scan(&mailEnabled, &smtpFrom, &consoleURL)
	if err != nil || !mailEnabled || stringsTrim(consoleURL) == "" {
		return "", "", mail.Transport{}, false
	}
	tr, trOK := mail.LoadTransport(ctx, pool)
	if !trOK {
		return "", "", mail.Transport{}, false
	}
	return smtpFrom, consoleURL, tr, true
}

func stringsTrim(s string) string {
	i := 0
	j := len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') {
		i++
	}
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n') {
		j--
	}
	return s[i:j]
}