//go:build !devhttp

package sdkcore

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInitPlainHTTPRejectedWithoutDevhttp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("plain http SessionURL must not send HTTP")
	}))
	t.Cleanup(srv.Close)

	SessionURL = "http://127.0.0.1:8080/v1/session"

	before := State()
	if got := Init("inst-9f3c", "sk-test-91"); got != 2 {
		t.Fatalf("Init plain http = %d, want 2", got)
	}
	if after := State(); after != before {
		t.Fatalf("State = %d, want unchanged %d", after, before)
	}
}
