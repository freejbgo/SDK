package heartbeat

import (
	"context"
	"crypto/x509"
	"net"
	"net/http"
	"net/url"
	"time"
)

// SetDialContextForTest redirects heartbeat dials (tests only).
func SetDialContextForTest(fn func(context.Context, string, string) (net.Conn, error)) {
	setDialContextForTest(fn)
}

// SetRootCAsForTest overrides TLS roots for tests only.
func SetRootCAsForTest(pool *x509.CertPool) {
	setRootCAsForTest(pool)
}

// SetServerCertPathForTest overrides the server certificate path (tests only).
func SetServerCertPathForTest(path string) {
	setServerCertPathForTest(path)
}

// PostTimeoutForTest exposes the heartbeat POST client timeout.
func PostTimeoutForTest() time.Duration {
	return postTimeout
}

// ProxyForTest returns the heartbeat transport proxy for req (tests only).
func ProxyForTest(req *http.Request) (*url.URL, error) {
	return heartbeatTransport().Proxy(req)
}
