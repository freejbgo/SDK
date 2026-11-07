package sdkcore

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestInitEmptyKeyReturns170StateUnchanged(t *testing.T) {
	resetEngineGlobals(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("empty key must not send HTTP")
	}))
	t.Cleanup(srv.Close)

	proxyURL, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("proxy url: %v", err)
	}
	bootstrapProxyURL = proxyURL
	t.Setenv("HTTP_PROXY", srv.URL)
	t.Setenv("HTTPS_PROXY", srv.URL)
	SessionURL = srv.URL + "/v1/session"

	before := State()
	if got := Init("inst-9f3c", ""); got != 170 {
		t.Fatalf("Init empty key = %d, want 170", got)
	}
	if after := State(); after != before {
		t.Fatalf("State after empty key = %d, want unchanged %d", after, before)
	}
}
