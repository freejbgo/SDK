package httpapi_test

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"testing"
)

func TestListInstancesForbiddenCursorCharsReturn400(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	cases := []struct {
		name  string
		value string
	}{
		{"plus", "a+b"},
		{"slash", "a/b"},
		{"equals", "a=b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := "cursor=" + url.QueryEscape(tc.value)
			resp := listInstances(t, srvURL, token, q)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status: %d", resp.StatusCode)
			}
			resp.Body.Close()
		})
	}
}

func TestListInstancesInvalidDecodedCursorBodyReturns400(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	bodies := []string{
		"2026-10-18T00:00:00Z",
		"2026-10-18T00:00:00Z/not-a-uuid",
		"not-a-time/11111111-1111-4111-8111-111111111111",
		"2026-10-18T00:00:00Z/11111111-1111-4111-8111-111111111111/x",
	}
	for _, body := range bodies {
		t.Run(body, func(t *testing.T) {
			cursor := base64.RawURLEncoding.EncodeToString([]byte(body))
			resp := listInstances(t, srvURL, token, "cursor="+url.QueryEscape(cursor))
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status: %d", resp.StatusCode)
			}
			resp.Body.Close()
		})
	}
}
