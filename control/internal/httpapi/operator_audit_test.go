package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func getOperatorAudit(t *testing.T, srvURL, token string) ([]byte, int) {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/operator/audit", nil)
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

func TestOperatorAuditRecordsCustomerFreeze(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	enableRegistration(t, pool, context.Background())
	email := "o7-audit@example.com"
	_ = registerCustomer(t, srvURL, email)

	raw, status := getOperatorCustomers(t, srvURL, opToken, "")
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var customerID string
	for _, item := range list.Items {
		if item.ID != "" {
			customerID = item.ID
			break
		}
	}
	if customerID == "" {
		t.Fatalf("no customer")
	}

	body, _ := json.Marshal(map[string]string{"status": "frozen"})
	req, err := http.NewRequest(http.MethodPatch, srvURL+"/v1/operator/customers/"+customerID, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("freeze: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("freeze status: %d", resp.StatusCode)
	}

	auditRaw, auditStatus := getOperatorAudit(t, srvURL, opToken)
	if auditStatus != http.StatusOK {
		t.Fatalf("audit status: %d body=%s", auditStatus, auditRaw)
	}
	var audit struct {
		Items []struct {
			Action     string `json:"action"`
			TargetType string `json:"targetType"`
			TargetID   string `json:"targetId"`
		} `json:"items"`
	}
	if err := json.Unmarshal(auditRaw, &audit); err != nil {
		t.Fatalf("audit decode: %v", err)
	}
	var found bool
	for _, ev := range audit.Items {
		if ev.Action == "customer.freeze" && ev.TargetType == "customer" && ev.TargetID == customerID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("freeze audit missing: %s", auditRaw)
	}
}

func TestGetOperatorAuditCustomerForbidden(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)
	raw, status := getOperatorAudit(t, srvURL, token)
	if status != http.StatusForbidden {
		t.Fatalf("status: %d body=%s", status, raw)
	}
}