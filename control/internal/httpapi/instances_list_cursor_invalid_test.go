package httpapi_test

import (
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
