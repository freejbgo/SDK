package httpapi_test

import (
	"net/http"
	"testing"
)

func getOperatorInstances(t *testing.T, srvURL, token string) *http.Response {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/operator/instances", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	return resp
}

func TestGetOperatorInstancesCustomerForbidden(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	resp := getOperatorInstances(t, srvURL, token)
	assertAPIError(t, resp, http.StatusForbidden, "forbidden")
}
