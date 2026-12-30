package heartbeat

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/url"
	"os"
)

const pinnedControlCertPath = "/etc/shield/control.crt"

var (
	dialContextOverride func(ctx context.Context, network, addr string) (net.Conn, error)
	rootCAsOverride     *x509.CertPool
)

func setDialContextForTest(fn func(context.Context, string, string) (net.Conn, error)) {
	dialContextOverride = fn
}

func setRootCAsForTest(pool *x509.CertPool) {
	rootCAsOverride = pool
}

func loadRootCAs() *x509.CertPool {
	if rootCAsOverride != nil {
		return rootCAsOverride
	}
	pool, err := x509.SystemCertPool()
	if err != nil {
		pool = x509.NewCertPool()
	}
	if pem, err := os.ReadFile(pinnedControlCertPath); err == nil {
		pool.AppendCertsFromPEM(pem)
	}
	return pool
}

func heartbeatTransport() *http.Transport {
	pool := loadRootCAs()
	tr := &http.Transport{
		Proxy: func(*http.Request) (*url.URL, error) { return nil, nil },
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    pool,
		},
	}
	if dialContextOverride != nil {
		tr.DialContext = dialContextOverride
	}
	return tr
}
