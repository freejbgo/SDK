package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func postOperatorNodeTrust(t *testing.T, srvURL, token, nodeID string) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/nodes/"+nodeID+"/trust", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post trust: %v", err)
	}
	return resp
}

func TestPostOperatorNodeTrustRequiresSPKIP445(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	nodeID := createOperatorNodeID(t, srvURL, token, "node-p445", "node-p445.example")

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	resp := postOperatorNodeTrust(t, srvURL, token, nodeID)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "spki_required" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch: before=%d after=%d", epochBefore, epochAfter)
	}
}

func TestPostOperatorNodeTrustFirstTimeP446(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	nodeID := createOperatorNodeID(t, srvURL, token, "node-p446", "node-p446.example")
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1 WHERE id = $2`, stringsRepeat("a", 64), nodeID); err != nil {
		t.Fatalf("spki: %v", err)
	}

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	resp := postOperatorNodeTrust(t, srvURL, token, nodeID)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var trusted bool
	if err := pool.QueryRow(ctx, "SELECT trusted FROM access_nodes WHERE id = $1", nodeID).Scan(&trusted); err != nil {
		t.Fatalf("trusted: %v", err)
	}
	if !trusted {
		t.Fatal("expected trusted true")
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore+1 {
		t.Fatalf("config_epoch: before=%d after=%d", epochBefore, epochAfter)
	}
}

func TestPostOperatorNodeTrustCustomerForbiddenP447(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "trust-node-cust@example.com")

	nodeID := createOperatorNodeID(t, srvURL, opToken, "node-p447", "node-p447.example")
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1 WHERE id = $2`, stringsRepeat("b", 64), nodeID); err != nil {
		t.Fatalf("spki: %v", err)
	}

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	resp := postOperatorNodeTrust(t, srvURL, custToken, nodeID)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	var trusted bool
	if err := pool.QueryRow(ctx, "SELECT trusted FROM access_nodes WHERE id = $1", nodeID).Scan(&trusted); err != nil {
		t.Fatalf("trusted: %v", err)
	}
	if trusted {
		t.Fatal("trusted should stay false")
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed")
	}
}

func TestPostOperatorNodeTrustIdempotentP448(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	nodeID := createOperatorNodeID(t, srvURL, token, "node-p448", "node-p448.example")
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET spki_sha256 = $1, trusted = true WHERE id = $2`, stringsRepeat("c", 64), nodeID); err != nil {
		t.Fatalf("update: %v", err)
	}

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	resp := postOperatorNodeTrust(t, srvURL, token, nodeID)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed on repeat trust")
	}
}

func stringsRepeat(s string, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = s[0]
	}
	return string(b)
}
