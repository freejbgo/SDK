package httpapi

import (
	"net/http"
	"net/url"
	"time"
)

// controlTestHTTPClient is shared by package httpapi tests (e.g. login hooks).
var controlTestHTTPClient = &http.Client{
	Timeout: 2 * time.Minute,
	Transport: &http.Transport{
		Proxy: func(*http.Request) (*url.URL, error) { return nil, nil },
	},
}
