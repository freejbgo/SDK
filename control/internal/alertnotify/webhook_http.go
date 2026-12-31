package alertnotify

import (
	"net/http"
	"time"
)

const webhookPOSTTimeout = 30 * time.Second

func webhookHTTPClient() *http.Client {
	return &http.Client{
		Timeout: webhookPOSTTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{
			DialContext:           dialWebhook,
			Proxy:                 http.ProxyFromEnvironment,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          4,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
	}
}