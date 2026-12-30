// Package sessionurl derives SDK session API hosts from console public URLs.
package sessionurl

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

// APIHostFromConsolePublicURL derives the SDK session API host as api.{registrable-style domain}.
// Example: https://111.aaa.com/path -> api.aaa.com
func APIHostFromConsolePublicURL(console string) (string, error) {
	console = strings.TrimSpace(console)
	if console == "" {
		return "", errors.New("empty console URL")
	}
	u, err := url.Parse(console)
	if err != nil {
		return "", err
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return "", errors.New("missing host")
	}
	if ip := net.ParseIP(host); ip != nil {
		return "", errors.New("console URL uses IP; configure a domain first")
	}
	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return "", errors.New("hostname too short")
	}
	mainDomain := strings.Join(parts[len(parts)-2:], ".")
	return "api." + mainDomain, nil
}

// SessionURLFromConsolePublicURL builds https://api.{mainDomain}/v1/session from the console login URL.
func SessionURLFromConsolePublicURL(console string) (string, error) {
	apiHost, err := APIHostFromConsolePublicURL(console)
	if err != nil {
		return "", err
	}
	return "https://" + apiHost + "/v1/session", nil
}