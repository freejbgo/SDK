package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func getOperatorUsage(t *testing.T, srvURL, token string) ([]byte, int) {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/operator/usage", nil)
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

func TestGetOperatorUsageListsInstanceSessions(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	enableRegistration(t, pool, context.Background())
	custToken := registerCustomer(t, srvURL, "o6-usage@example.com")
	instName := "usage-inst"
	_ = createCustomerInstanceID(t, srvURL, custToken, instName)

	raw, status := getOperatorUsage(t, srvURL, opToken)
	if status != http.StatusOK {
		t.Fatalf("status: %d body=%s", status, raw)
	}
	var body struct {
		Summary struct {
			InstanceCount     int  `json:"instanceCount"`
			ActiveSessions    int  `json:"activeSessions"`
			BandwidthMeasured bool `json:"bandwidthMeasured"`
		} `json:"summary"`
		Items []struct {
			CustomerLoginName string `json:"customerLoginName"`
			InstanceName    string `json:"instanceName"`
			ActiveSessions  int    `json:"activeSessions"`
			DeviceLimit     int    `json:"deviceLimit"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Summary.InstanceCount < 1 || body.Summary.ActiveSessions != 0 || body.Summary.BandwidthMeasured {
		t.Fatalf("summary: %+v", body.Summary)
	}
	var found bool
	for _, item := range body.Items {
		if item.InstanceName == instName {
			found = true
			if item.CustomerLoginName == "" {
				t.Fatalf("customerLoginName empty for %s", instName)
			}
			if item.ActiveSessions != 0 || item.DeviceLimit < 1 {
				t.Fatalf("item: %+v", item)
			}
		}
	}
	if !found {
		t.Fatalf("instance not in usage: %s", raw)
	}
}

func TestGetOperatorUsageCustomerForbidden(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)
	raw, status := getOperatorUsage(t, srvURL, token)
	if status != http.StatusForbidden {
		t.Fatalf("status: %d body=%s", status, raw)
	}
}

func TestGetOperatorUsageExportCSV(t *testing.T) {
	_, srvURL, opToken := setupOperatorHTTPServer(t)
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/operator/usage/export.csv", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	if ct := resp.Header.Get("Content-Type"); ct == "" {
		t.Fatalf("missing content-type")
	}
	if len(raw) < 20 || raw[0] != 'c' { // customer_email
		t.Fatalf("csv: %q", string(raw[:min(80, len(raw))]))
	}
}