package mobile

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	sdkcore "shield/sdk-core"
)

func TestInitEmptyKeyReturns170P839(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("empty key must not send HTTP")
	}))
	t.Cleanup(srv.Close)

	proxyURL, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("proxy url: %v", err)
	}
	sdkcore.SetBootstrapProxyURLForTest(proxyURL)
	t.Cleanup(func() { sdkcore.SetBootstrapProxyURLForTest(nil) })
	t.Setenv("HTTP_PROXY", srv.URL)
	t.Setenv("HTTPS_PROXY", srv.URL)
	sdkcore.SessionURL = srv.URL + "/v1/session"
	t.Cleanup(func() { sdkcore.SessionURL = "" })

	before := sdkcore.State()
	var s Shield
	if got := s.Init("550e8400-e29b-41d4-a716-446655440000", ""); got != 170 {
		t.Fatalf("Init empty key = %d, want 170", got)
	}
	if after := sdkcore.State(); after != before {
		t.Fatalf("State after empty key = %d, want unchanged %d", after, before)
	}
}
