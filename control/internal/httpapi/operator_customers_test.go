package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/google/uuid"
)

func getOperatorCustomers(t *testing.T, srvURL, token, cursor string) ([]byte, int) {
	listURL := srvURL + "/v1/operator/customers"
	if cursor != "" {
		listURL += "?cursor=" + url.QueryEscape(cursor)
	}
	req, err := http.NewRequest(http.MethodGet, listURL, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return raw, resp.StatusCode
}

func TestGetOperatorCustomersListsCustomers(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	enableRegistration(t, pool, context.Background())
	custToken := registerCustomer(t, srvURL, "o1-list@example.com")
	_ = createCustomerInstanceID(t, srvURL, custToken, "inst-a")

	raw, status := getOperatorCustomers(t, srvURL, opToken, "")
	if status != http.StatusOK {
		t.Fatalf("status: %d body=%s", status, raw)
	}
	var list struct {
		Items []struct {
			Email         string `json:"email"`
			Status        string `json:"status"`
			InstanceCount int    `json:"instanceCount"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var found bool
	for _, item := range list.Items {
		if item.Email == "o1-list@example.com" {
			found = true
			if item.Status != "active" || item.InstanceCount != 1 {
				t.Fatalf("item: %+v", item)
			}
		}
	}
	if !found {
		t.Fatalf("customer not in %s", raw)
	}
}

func TestPatchOperatorCustomerFreezesLogin(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	enableRegistration(t, pool, context.Background())
	email := "o1-freeze@example.com"
	_ = registerCustomer(t, srvURL, email)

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
		if item.Email == email {
			customerID = item.ID
			break
		}
	}
	if customerID == "" {
		t.Fatal("customer id missing")
	}

	patchBody := []byte(`{"status":"frozen"}`)
	req, err := http.NewRequest(http.MethodPatch, srvURL+"/v1/operator/customers/"+customerID, bytes.NewReader(patchBody))
	if err != nil {
		t.Fatalf("patch req: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("patch status: %d", resp.StatusCode)
	}

	loginResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/login", "application/json", bytes.NewReader([]byte(
		`{"loginName":"`+loginNameForTestEmail(email)+`","password":"secret-12"}`,
	)))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("login status: %d", loginResp.StatusCode)
	}
}

func TestDeleteOperatorCustomerRemovesInstances(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "o1-del@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "to-delete")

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
		if item.Email == "o1-del@example.com" {
			customerID = item.ID
			break
		}
	}
	if customerID == "" {
		t.Fatal("customer id")
	}

	delReq, err := http.NewRequest(http.MethodDelete, srvURL+"/v1/operator/customers/"+customerID, nil)
	if err != nil {
		t.Fatalf("del req: %v", err)
	}
	delReq.Header.Set("Authorization", "Bearer "+opToken)
	delResp, err := controlTestHTTPClient.Do(delReq)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status: %d", delResp.StatusCode)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instances WHERE id = $1", uuid.MustParse(instanceID)).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Fatalf("instance still exists")
	}
}