//go:build !devhttp

package sdkcore

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestInitPlainHTTPRejectedWithoutDevhttp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("plain http SessionURL must not send HTTP")
	}))
	t.Cleanup(srv.Close)

	plainHost, _, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split httptest addr: %v", err)
	}
	// Use a port where nothing is listening (not the httptest server's port).
	setSessionURLForTest("http://" + net.JoinHostPort(plainHost, strconv.Itoa(mustFreeTCPPortOn(t, plainHost))) + "/v1/session")

	before := State()
	if got := Init("inst-9f3c", "sk-test-91"); got != 2 {
		t.Fatalf("Init plain http = %d, want 2", got)
	}
	if after := State(); after != before {
		t.Fatalf("State = %d, want unchanged %d", after, before)
	}
}
