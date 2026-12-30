package httpapi_test

import (
	"context"
	"net/http"
	"testing"
)

func postOperatorNodeUntrust(t *testing.T, srvURL, token, nodeID string) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/nodes/"+nodeID+"/untrust", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post untrust: %v", err)
	}
	return resp
}

func TestPostOperatorNodeUntrustTrustedNode(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	nodeID := createOperatorNodeID(t, srvURL, token, "node-untrust-a", "node-untrust-a.example")
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1, trusted = true WHERE id = $2`, stringsRepeat("c", 64), nodeID); err != nil {
		t.Fatalf("seed: %v", err)
	}

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	resp := postOperatorNodeUntrust(t, srvURL, token, nodeID)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var trusted bool
	if err := pool.QueryRow(ctx, `SELECT trusted FROM access_nodes WHERE id = $1`, nodeID).Scan(&trusted); err != nil {
		t.Fatalf("trusted: %v", err)
	}
	if trusted {
		t.Fatal("trusted should be false")
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore+1 {
		t.Fatalf("config_epoch: before=%d after=%d", epochBefore, epochAfter)
	}
}

func TestPostOperatorNodeUntrustAlreadyUntrusted(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	nodeID := createOperatorNodeID(t, srvURL, token, "node-untrust-b", "node-untrust-b.example")

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	resp := postOperatorNodeUntrust(t, srvURL, token, nodeID)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch should not change: before=%d after=%d", epochBefore, epochAfter)
	}
}