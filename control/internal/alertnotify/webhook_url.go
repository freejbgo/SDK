package alertnotify

import (
	"net/url"
	"strings"
)

// WebhookURLOK reports whether an operator-configured alert webhook URL is safe to POST from control.
func WebhookURLOK(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	if len(s) > 2048 {
		return false
	}
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		return false
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return false
	}
	host := strings.TrimSpace(strings.ToLower(u.Hostname()))
	if host == "" || webhookHostBlocked(host) {
		return false
	}
	return true
}