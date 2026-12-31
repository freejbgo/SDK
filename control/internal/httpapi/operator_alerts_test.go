package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

)

func getOperatorAlerts(t *testing.T, srvURL, token string) ([]byte, int) {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/operator/alerts", nil)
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

func TestOperatorAlertsStaleTrustedNode(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	insertTestAccessNode(t, pool, ctx, "stale-node", "stale.example", "203.0.113.10", "203.0.113.10")
	old := time.Now().UTC().Add(-2 * time.Hour)
	_, err := pool.Exec(ctx, `
		UPDATE access_nodes
		SET trusted = true, last_heartbeat_at = $1, region = 'test'
		WHERE name = 'stale-node'
	`, old)
	if err != nil {
		t.Fatalf("update node: %v", err)
	}

	raw, status := getOperatorAlerts(t, srvURL, opToken)
	if status != http.StatusOK {
		t.Fatalf("status: %d body=%s", status, raw)
	}
	var body struct {
		Items []struct {
			Kind     string `json:"kind"`
			NodeName string `json:"nodeName"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var found bool
	for _, item := range body.Items {
		if item.Kind == "node.offline" && item.NodeName == "stale-node" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("stale node alert missing: %s", raw)
	}
}