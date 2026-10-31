package heartbeat

import (
	"context"
	"crypto/x509"
	"net"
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
