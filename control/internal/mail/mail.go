package mail

import (
	"context"
	"fmt"
	"net/smtp"
	"os"
	"strconv"
	"strings"
)

// Send delivers a plain-text message when SMTP is configured via environment.
// SHIELD_SMTP_HOST (required to send), SHIELD_SMTP_PORT (default 587),
// SHIELD_SMTP_USER, SHIELD_SMTP_PASSWORD (optional), SHIELD_SMTP_FROM (fallback From).
func Send(ctx context.Context, from, to, subject, body string) error {
	_ = ctx
	host := strings.TrimSpace(os.Getenv("SHIELD_SMTP_HOST"))
	if host == "" {
		return fmt.Errorf("smtp not configured")
	}
	port := 587
	if p := strings.TrimSpace(os.Getenv("SHIELD_SMTP_PORT")); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("invalid smtp port")
		}
		port = n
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
	user := os.Getenv("SHIELD_SMTP_USER")
	pass := os.Getenv("SHIELD_SMTP_PASSWORD")
	var auth smtp.Auth
	if user != "" {
		auth = smtp.PlainAuth("", user, pass, host)
	}
	return smtp.SendMail(addr, auth, from, []string{to}, msg)
}

func Configured() bool {
	return strings.TrimSpace(os.Getenv("SHIELD_SMTP_HOST")) != ""
}