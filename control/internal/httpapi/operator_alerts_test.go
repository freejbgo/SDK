package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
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
	nodeID := uuid.New()
	old := time.Now().UTC().Add(-2 * time.Hour)
	_, err := pool.Exec(ctx, `
		INSERT INTO access_nodes (
			id, name, host, dial_addr, egress_ip, region, secret_hash, trusted, last_heartbeat_at
		) VALUES (
			$1, 'stale-node', 'stale.example', '203.0.113.10', '203.0.113.10', 'test', $2, true, $3
		)
	`, nodeID, "hash-"+nodeID.String(), old)
	if err != nil {
		t.Fatalf("insert node: %v", err)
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