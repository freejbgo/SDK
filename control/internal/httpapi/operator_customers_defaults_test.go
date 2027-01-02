package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func patchOperatorCustomerBody(t *testing.T, srvURL, opToken, id string, body []byte) int {
	req, err := http.NewRequest(http.MethodPatch, srvURL+"/v1/operator/customers/"+id, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestCustomerNewInstanceDefaultsAppliedOnCreate(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)

	custToken := registerCustomer(t, srvURL, "o3-defaults@example.com")
	raw, status := getOperatorCustomers(t, srvURL, opToken, "")
	if status != http.StatusOK {
		t.Fatalf("list: %d", status)
	}
	var list struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(list.Items) != 1 {
		t.Fatalf("items: %d", len(list.Items))
	}
	custID := list.Items[0].ID

	body, _ := json.Marshal(map[string]any{
		"newInstanceDefaults": map[string]int{
			"trialDays":         30,
			"deviceLimit":       3,
			"concurrencyLimit":  30,
			"bandwidthMbps":     30,
		},
	})
	if patchOperatorCustomerBody(t, srvURL, opToken, custID, body) != http.StatusNoContent {
		t.Fatal("patch defaults")
	}

	instID := createCustomerInstanceID(t, srvURL, custToken, "with-defaults")
	var device, concur, bw int
	var trialDays int
	if err := pool.QueryRow(ctx, `
		SELECT device_limit, concurrency_limit, bandwidth_mbps,
			EXTRACT(day FROM (expire_at - created_at))
		FROM instances WHERE id = $1
	`, instID).Scan(&device, &concur, &bw, &trialDays); err != nil {
		t.Fatalf("row: %v", err)
	}
	if device != 3 || concur != 3 || bw != 30 {
		t.Fatalf("limits: device=%d concurrency=%d bandwidth=%d", device, concur, bw)
	}
	if trialDays < 29 || trialDays > 31 {
		t.Fatalf("trial days span: %d", trialDays)
	}
}

func TestCustomerClearNewInstanceDefaults(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "o3-clear@example.com")

	raw, _ := getOperatorCustomers(t, srvURL, opToken, "")
	var list struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	custID := list.Items[0].ID

	setBody, _ := json.Marshal(map[string]any{
		"newInstanceDefaults": map[string]int{
			"trialDays": 14, "deviceLimit": 4, "concurrencyLimit": 40, "bandwidthMbps": 40,
		},
	})
	if patchOperatorCustomerBody(t, srvURL, opToken, custID, setBody) != http.StatusNoContent {
		t.Fatal("set defaults")
	}
	clearBody := []byte(`{"clearNewInstanceDefaults":true}`)
	if patchOperatorCustomerBody(t, srvURL, opToken, custID, clearBody) != http.StatusNoContent {
		t.Fatal("clear defaults")
	}

	var trial *int
	if err := pool.QueryRow(ctx, `SELECT default_trial_days FROM users WHERE id = $1`, custID).Scan(&trial); err != nil {
		t.Fatalf("user: %v", err)
	}
	if trial != nil {
		t.Fatalf("expected null defaults, got %v", *trial)
	}

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_device_limit = 99 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}
	instID := createCustomerInstanceID(t, srvURL, custToken, "after-clear")
	var device int
	if err := pool.QueryRow(ctx, `SELECT device_limit FROM instances WHERE id = $1`, instID).Scan(&device); err != nil {
		t.Fatalf("instance: %v", err)
	}
	if device != 99 {
		t.Fatalf("device_limit: %d", device)
	}
}