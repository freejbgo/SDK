package sdkcore

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInitEmptySessionURLReturns2NoHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("empty SessionURL must not send HTTP")
	}))
	t.Cleanup(srv.Close)

	setSessionURLForTest("")

	before := State()
	if got := Init("inst-9f3c", "sk-test-91"); got != 2 {
		t.Fatalf("Init empty SessionURL = %d, want 2", got)
	}
	if after := State(); after != before {
		t.Fatalf("State = %d, want unchanged %d", after, before)
	}
}

func TestInitEmptySessionURLAndEmptyKeyReturns170NoHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("empty key must not send HTTP")
	}))
	t.Cleanup(srv.Close)

	setSessionURLForTest("")

	if got := Init("inst-9f3c", ""); got != 170 {
		t.Fatalf("Init empty key with empty SessionURL = %d, want 170", got)
	}
}
