package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"shield/control/internal/ipaccess"
)

func putPlatformIPAccess(t *testing.T, srvURL, opToken string, control, session, nodeIngress map[string]any) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"control":     control,
		"session":     session,
		"nodeIngress": nodeIngress,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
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

func TestPlatformIPAccessOpenModeDoesNotStoreEntries(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	openBody := map[string]any{
		"mode":       ipaccess.ModeOpen,
		"entries":    []string{"10.0.0.0/8", "203.0.113.1/32"},
		"geoRegions": []string{"ct:CN", "cont:AS"},
	}
	putPlatformIPAccess(t, srvURL, opToken, openBody, openBody, openBody)

	var entN, geoN int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM ip_access_entries`).Scan(&entN); err != nil {
		t.Fatalf("count entries: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM ip_access_geo_entries`).Scan(&geoN); err != nil {
		t.Fatalf("count geo: %v", err)
	}
	if entN != 0 || geoN != 0 {
		t.Fatalf("open mode stored platform rows: entries=%d geo=%d", entN, geoN)
	}

	var ctrlMode, sessMode, nodeMode string
	if err := pool.QueryRow(ctx, `
		SELECT ip_access_control_mode, ip_access_session_mode, ip_access_node_ingress_mode
		FROM system_settings WHERE id = 1
	`).Scan(&ctrlMode, &sessMode, &nodeMode); err != nil {
		t.Fatalf("modes: %v", err)
	}
	if ctrlMode != ipaccess.ModeOpen || sessMode != ipaccess.ModeOpen || nodeMode != ipaccess.ModeOpen {
		t.Fatalf("modes: control=%q session=%q node=%q", ctrlMode, sessMode, nodeMode)
	}
}