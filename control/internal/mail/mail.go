package mail

import (
	"context"
	"fmt"
	"net/smtp"
	"os"
	"strings"
)

// Send delivers plain text using SHIELD_SMTP_* environment variables only.
func Send(ctx context.Context, from, to, subject, body string) error {
	_ = ctx
	t, ok := TransportFromEnv()
	if !ok {
		return fmt.Errorf("smtp not configured")
	}
	return SendWithTransport(t, from, to, subject, body)
}

// SendWithTransport delivers a plain-text message.
func SendWithTransport(t Transport, from, to, subject, body string) error {
	host := strings.TrimSpace(t.Host)
	if host == "" {
		return fmt.Errorf("smtp not configured")
	}
	port := t.Port
	if port < 1 || port > 65535 {
		port = 587
	}
	from = strings.TrimSpace(from)
	if from == "" {
		from = strings.TrimSpace(os.Getenv("SHIELD_SMTP_FROM"))
	}
	if from == "" {
		return fmt.Errorf("from address missing")
	}
	to = strings.TrimSpace(to)
	if to == "" || !strings.Contains(to, "@") {
		return fmt.Errorf("invalid to")
	}
	addr := fmt.Sprintf("%s:%d", host, port)
	msg := []byte(
		"From: " + from + "\r\n" +
			"To: " + to + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n" +
			"\r\n" +
			body + "\r\n",
	)
	user := strings.TrimSpace(t.User)
	var auth smtp.Auth
	if user != "" {
		auth = smtp.PlainAuth("", user, t.Password, host)
	}
	return smtp.SendMail(addr, auth, from, []string{to}, msg)
}