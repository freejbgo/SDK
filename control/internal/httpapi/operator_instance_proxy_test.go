package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestOperatorCreateAndDeleteInstance(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	enableRegistration(t, pool, context.Background())
	custToken := registerCustomer(t, srvURL, "op-proxy@example.com")
	_ = custToken

	raw, _ := getOperatorCustomers(t, srvURL, opToken, "")
	var list struct {
		Items []struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"items"`
	}
	_ = json.Unmarshal(raw, &list)
	var customerID string
	for _, item := range list.Items {
		if item.Email == "op-proxy@example.com" {
			customerID = item.ID
			break
		}
	}
	if customerID == "" {
		t.Fatal("customer id")
	}

	body, _ := json.Marshal(map[string]string{"name": "ops-created"})
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/customers/"+customerID+"/instances", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("req: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status: %d", resp.StatusCode)
	}
	var inst struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&inst)
	if inst.ID == "" {
		t.Fatal("instance id")
	}

	delReq, err := http.NewRequest(http.MethodDelete, srvURL+"/v1/operator/instances/"+inst.ID, nil)
	if err != nil {
		t.Fatalf("del req: %v", err)
	}
	delReq.Header.Set("Authorization", "Bearer "+opToken)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status: %d", delResp.StatusCode)
	}
}