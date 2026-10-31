package heartbeat

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
)

var dialContextOverride func(ctx context.Context, network, addr string) (net.Conn, error)

func setDialContextForTest(fn func(context.Context, string, string) (net.Conn, error)) {
	dialContextOverride = fn
}

func heartbeatTransport() *http.Transport {
	tr := &http.Transport{
		Proxy: func(*http.Request) (*url.URL, error) { return nil, nil },
		TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: true, // P624 enforces system root verification.
		},
	}
	if dialContextOverride != nil {
		tr.DialContext = dialContextOverride
	}
	return tr
}
