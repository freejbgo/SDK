package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestForgotPasswordRateLimited(t *testing.T) {
	pool, mr, rdb := setupOperator(t)
	defer pool.Close()
	defer rdb.Close()

	srv := httptest.NewServer(New(pool, rdb))
	defer srv.Close()

	body := []byte(`{"email":"someone@example.com"}`)
	for i := 0; i < rateLimitMaxForgotPasswordPOST; i++ {
		resp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/forgot-password", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("post %d: %v", i+1, err)
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close()
			t.Fatalf("request %d: rate limited early", i+1)
		}
		resp.Body.Close()
	}
	resp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/forgot-password", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("post over limit: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status %d, want 429", resp.StatusCode)
	}
	for _, k := range mr.Keys() {
		if !strings.HasPrefix(k, "rl:forgot_password:") {
			t.Fatalf("unexpected redis key %q", k)
		}
	}
}