package alertnotify

import (
	"net/http"
	"net/url"
	"testing"
)

func TestWebhookHTTPCheckRedirect(t *testing.T) {
	c := webhookHTTPClient()
	prev := &http.Request{URL: &url.URL{Scheme: "https", Host: "hooks.example.com", Path: "/a"}}
	next := &http.Request{URL: &url.URL{Scheme: "http", Host: "127.0.0.1", Path: "/b"}}
	err := c.CheckRedirect(next, []*http.Request{prev})
	if err != http.ErrUseLastResponse {
		t.Fatalf("want ErrUseLastResponse, got %v", err)
	}
}