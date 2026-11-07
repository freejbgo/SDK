package httpapi_test

import (
	"net/http"
	"net/url"
	"time"
)

// controlTestHTTPClient calls in-process httptest servers without HTTP_PROXY interference.
var controlTestHTTPClient = &http.Client{
	Timeout: 2 * time.Minute,
	Transport: &http.Transport{
		Proxy: func(*http.Request) (*url.URL, error) { return nil, nil },
	},
}
