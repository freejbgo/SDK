package sdkcore

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInitBadSessionPathReturns2StateUnchanged(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("invalid address must not send HTTP")
	}))
	t.Cleanup(srv.Close)

	setSessionURLForTest("https://shield.example/v1/session/extra")

	before := State()
	if got := Init("inst-9f3c", "sk-test-91"); got != 2 {
		t.Fatalf("Init bad path = %d, want 2", got)
	}
	if after := State(); after != before {
		t.Fatalf("State after bad address = %d, want unchanged %d", after, before)
	}
}
