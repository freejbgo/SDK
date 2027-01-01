package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/netip"
	"testing"

	"shield/control/internal/geoip"
	"shield/control/internal/ipaccess"
)

func putCustomerInstanceSessionIPAccess(t *testing.T, srvURL, custToken, instanceID string, body []byte) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, srvURL+"/v1/instances/"+instanceID+"/ip-access/session", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode
}

func putOperatorInstanceSessionIPAccess(t *testing.T, srvURL, opToken, instanceID string, body []byte) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, srvURL+"/v1/operator/instances/"+instanceID+"/ip-access/session", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+opToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode
}

func putPlatformSessionIPAccess(t *testing.T, srvURL, opToken string, mode string, entries []string) {
	t.Helper()
	payload, _ := json.Marshal(map[string]any{
		"control":     map[string]any{"mode": ipaccess.ModeOpen, "entries": []string{}, "geoRegions": []string{}},
		"session":     map[string]any{"mode": mode, "entries": entries, "geoRegions": []string{}},
		"nodeIngress": map[string]any{"mode": ipaccess.ModeOpen, "entries": []string{}, "geoRegions": []string{}},
	})
	req, err := http.NewRequest(http.MethodPut, srvURL+"/v1/operator/security/ip-access", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+opToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("put platform: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("platform ip access: %d", resp.StatusCode)
	}
}

func TestInstanceSessionIPAccessGeoRegionBlacklist(t *testing.T) {
	defer geoip.SetLookupForTest(func(ip netip.Addr) (string, bool) {
		if ip.String() == "203.0.113.8" {
			return "JP", true
		}
		return "US", true
	})()
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "inst-ip-geo@example.com")
	instID, key := createInstanceWithKey(t, srvURL, custToken)

	putPlatformSessionIPAccess(t, srvURL, opToken, ipaccess.ModeOpen, nil)
	payload, _ := json.Marshal(map[string]any{
		"mode": ipaccess.ModeBlacklist, "entries": []string{}, "geoRegions": []string{"ct:JP"},
	})
	if st := putOperatorInstanceSessionIPAccess(t, srvURL, opToken, instID, payload); st != http.StatusNoContent {
		t.Fatalf("put geo blacklist: %d", st)
	}
	sessBody := sessionBody(instID, key, "windows", "0.1.0")
	resp, _ := postSessionWithRequest(t, srvURL, sessBody, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "203.0.113.8")
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("JP geo block: %d", resp.StatusCode)
	}
	resp2, _ := postSessionWithRequest(t, srvURL, sessBody, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "203.0.113.9")
	})
	if resp2.StatusCode == http.StatusForbidden {
		t.Fatal("non-JP should not match ct:JP")
	}
}

func TestInstanceSessionIPAccessInheritPlatformBlacklist(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "inst-ip-inherit@example.com")
	instID, key := createInstanceWithKey(t, srvURL, custToken)

	putPlatformSessionIPAccess(t, srvURL, opToken, ipaccess.ModeBlacklist, []string{"203.0.113.8/32"})
	body, _ := json.Marshal(map[string]any{
		"mode": ipaccess.ModeInherit, "entries": []string{}, "geoRegions": []string{},
	})
	if st := putOperatorInstanceSessionIPAccess(t, srvURL, opToken, instID, body); st != http.StatusNoContent {
		t.Fatalf("put instance inherit: %d", st)
	}

	sessBody := sessionBody(instID, key, "windows", "0.1.0")
	resp, _ := postSessionWithRequest(t, srvURL, sessBody, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "203.0.113.8")
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("blacklisted ip: %d", resp.StatusCode)
	}
	resp2, _ := postSessionWithRequest(t, srvURL, sessBody, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "203.0.113.9")
	})
	if resp2.StatusCode == http.StatusForbidden {
		t.Fatal("other ip should not hit platform blacklist")
	}
}

func postSessionReleaseWithIP(t *testing.T, srvURL, instanceID, key, serial, xff string) int {
	t.Helper()
	body, _ := json.Marshal(map[string]string{
		"instanceId": instanceID,
		"key":        key,
		"certSerial": serial,
	})
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/session/release", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode
}

func TestInstanceSessionIPAccessReleaseRespectsWhitelist(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "inst-ip-rel@example.com")
	instID, key := createInstanceWithKey(t, srvURL, custToken)

	putPlatformSessionIPAccess(t, srvURL, opToken, ipaccess.ModeOpen, nil)
	payload, _ := json.Marshal(map[string]any{
		"mode": ipaccess.ModeWhitelist, "entries": []string{"203.0.113.9/32"}, "geoRegions": []string{},
	})
	if st := putOperatorInstanceSessionIPAccess(t, srvURL, opToken, instID, payload); st != http.StatusNoContent {
		t.Fatalf("put whitelist: %d", st)
	}
	if st := postSessionReleaseWithIP(t, srvURL, instID, key, "abc123", "203.0.113.8"); st != http.StatusForbidden {
		t.Fatalf("release from non-whitelist ip: %d", st)
	}
}

func TestInstanceSessionIPOpenModeDoesNotStoreEntries(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "inst-ip-open@example.com")
	instID, _ := createInstanceWithKey(t, srvURL, custToken)

	putPlatformSessionIPAccess(t, srvURL, opToken, ipaccess.ModeOpen, nil)
	payload, _ := json.Marshal(map[string]any{
		"mode": ipaccess.ModeOpen, "entries": []string{"10.0.0.0/8"}, "geoRegions": []string{"ct:US"},
	})
	if st := putOperatorInstanceSessionIPAccess(t, srvURL, opToken, instID, payload); st != http.StatusNoContent {
		t.Fatalf("put open: %d", st)
	}
	var entN, geoN int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM instance_ip_access_entries WHERE instance_id = $1`, instID).Scan(&entN); err != nil {
		t.Fatalf("count entries: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM instance_ip_access_geo_entries WHERE instance_id = $1`, instID).Scan(&geoN); err != nil {
		t.Fatalf("count geo: %v", err)
	}
	if entN != 0 || geoN != 0 {
		t.Fatalf("open mode stored rows: entries=%d geo=%d", entN, geoN)
	}
}

func TestInstanceSessionIPAccessOverrideWhitelist(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "inst-ip-wl@example.com")
	instID, key := createInstanceWithKey(t, srvURL, custToken)

	putPlatformSessionIPAccess(t, srvURL, opToken, ipaccess.ModeOpen, nil)
	payload, _ := json.Marshal(map[string]any{
		"mode":       ipaccess.ModeWhitelist,
		"entries":    []string{"203.0.113.9/32"},
		"geoRegions": []string{},
	})
	if st := putOperatorInstanceSessionIPAccess(t, srvURL, opToken, instID, payload); st != http.StatusNoContent {
		t.Fatalf("put whitelist: %d", st)
	}

	sessBody := sessionBody(instID, key, "windows", "0.1.0")
	bad, _ := postSessionWithRequest(t, srvURL, sessBody, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "203.0.113.8")
	})
	if bad.StatusCode != http.StatusForbidden {
		t.Fatalf("not on whitelist: %d", bad.StatusCode)
	}
	good, raw := postSessionWithRequest(t, srvURL, sessBody, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "203.0.113.9")
	})
	if good.StatusCode == http.StatusForbidden {
		t.Fatalf("whitelisted ip forbidden body=%s", raw)
	}
}