package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestOperatorImpersonateCustomer(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	enableRegistration(t, pool, context.Background())
	_ = registerCustomer(t, srvURL, "impersonate@example.com")

	raw, status := getOperatorCustomers(t, srvURL, opToken, "")
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var customerID string
	for _, item := range list.Items {
		if item.Email == "impersonate@example.com" {
			customerID = item.ID
			break
		}
	}
	if customerID == "" {
		t.Fatal("customer id")
	}

	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/customers/"+customerID+"/impersonate", nil)
	if err != nil {
		t.Fatalf("req: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("impersonate status: %d", resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
		Role  string `json:"role"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Role != "customer" || out.Email != "impersonate@example.com" || out.Token == "" {
		t.Fatalf("out: %+v", out)
	}

	instReq, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances", nil)
	if err != nil {
		t.Fatalf("inst req: %v", err)
	}
	instReq.Header.Set("Authorization", "Bearer "+out.Token)
	instResp, err := http.DefaultClient.Do(instReq)
	if err != nil {
		t.Fatalf("instances: %v", err)
	}
	instResp.Body.Close()
	if instResp.StatusCode != http.StatusOK {
		t.Fatalf("instances status: %d", instResp.StatusCode)
	}
}