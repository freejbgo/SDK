package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func patchOperatorInstance(t *testing.T, srvURL, opToken, id string, body []byte) (*http.Response, []byte) {
	req, err := http.NewRequest(http.MethodPatch, srvURL+"/v1/operator/instances/"+id, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, raw
}

func postOperatorInstanceDisable(t *testing.T, srvURL, opToken, id string) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/instances/"+id+"/disable", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("disable: %v", err)
	}
	return resp
}

func postOperatorInstanceEnable(t *testing.T, srvURL, opToken, id string) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/instances/"+id+"/enable", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("enable: %v", err)
	}
	return resp
}

func TestOperatorPatchInstanceRenewAndLimits(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "o2-patch@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "patch-me")

	future := time.Now().UTC().Add(365 * 24 * time.Hour)
	body, _ := json.Marshal(map[string]any{
		"expireAt":          future.Format(time.RFC3339Nano),
		"deviceLimit":       5,
		"concurrencyLimit":  50,
		"bandwidthMbps":     100,
	})
	resp, raw := patchOperatorInstance(t, srvURL, opToken, instanceID, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		DeviceLimit      int         `json:"deviceLimit"`
		ConcurrencyLimit int         `json:"concurrencyLimit"`
		BandwidthMbps    int         `json:"bandwidthMbps"`
		Status           string      `json:"status"`
		NodeGroupID      interface{} `json:"nodeGroupId"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.NodeGroupID != nil {
		t.Fatalf("nodeGroupId: %v", out.NodeGroupID)
	}
	if out.DeviceLimit != 5 || out.ConcurrencyLimit != 50 || out.BandwidthMbps != 100 {
		t.Fatalf("limits: %+v", out)
	}
	if out.Status != "active" {
		t.Fatalf("status: %q", out.Status)
	}

	var dbDevice int
	var dbStatus string
	if err := pool.QueryRow(ctx, `
		SELECT device_limit, status FROM instances WHERE id = $1
	`, uuid.MustParse(instanceID)).Scan(&dbDevice, &dbStatus); err != nil {
		t.Fatalf("row: %v", err)
	}
	if dbDevice != 5 || dbStatus != "active" {
		t.Fatalf("db device=%d status=%q", dbDevice, dbStatus)
	}
}

func TestOperatorPatchExpiredInstanceReactivates(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "o2-expired@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "was-expired")

	past := time.Now().UTC().Add(-48 * time.Hour)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'expired', expire_at = $2 WHERE id = $1`, uuid.MustParse(instanceID), past); err != nil {
		t.Fatalf("expire: %v", err)
	}

	future := time.Now().UTC().Add(30 * 24 * time.Hour)
	body, _ := json.Marshal(map[string]any{
		"expireAt": future.Format(time.RFC3339Nano),
	})
	resp, raw := patchOperatorInstance(t, srvURL, opToken, instanceID, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch: %d body=%s", resp.StatusCode, raw)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM instances WHERE id = $1`, uuid.MustParse(instanceID)).Scan(&status); err != nil {
		t.Fatalf("status: %v", err)
	}
	if status != "active" {
		t.Fatalf("status: %q", status)
	}
}

func TestOperatorDisableEnableInstance(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "o2-dis@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "dis-me")

	resp := postOperatorInstanceDisable(t, srvURL, opToken, instanceID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("disable: %d", resp.StatusCode)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM instances WHERE id = $1`, uuid.MustParse(instanceID)).Scan(&status); err != nil {
		t.Fatalf("status: %v", err)
	}
	if status != "disabled" {
		t.Fatalf("status: %q", status)
	}

	resp2 := postOperatorInstanceEnable(t, srvURL, opToken, instanceID)
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusNoContent {
		t.Fatalf("enable: %d", resp2.StatusCode)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM instances WHERE id = $1`, uuid.MustParse(instanceID)).Scan(&status); err != nil {
		t.Fatalf("status: %v", err)
	}
	if status != "active" {
		t.Fatalf("status: %q", status)
	}
}

func TestOperatorPatchInstanceCustomerForbidden(t *testing.T) {
	pool, srvURL, _ := setupOperatorHTTPServer(t)
	enableRegistration(t, pool, context.Background())
	custToken := registerCustomer(t, srvURL, "o2-forbid@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "forbid")

	body := []byte(`{"deviceLimit":2}`)
	resp, _ := patchOperatorInstance(t, srvURL, custToken, instanceID, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}