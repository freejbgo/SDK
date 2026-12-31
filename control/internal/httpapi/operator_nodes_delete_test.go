package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func deleteOperatorNode(t *testing.T, srvURL, token, nodeID string) *http.Response {
	req, err := http.NewRequest(http.MethodDelete, srvURL+"/v1/operator/nodes/"+nodeID, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	return resp
}

func createOperatorNodeID(t *testing.T, srvURL, token, name, host string) string {
	body := []byte(`{
		"name":"` + name + `",
		"host":"` + host + `",
		"dialAddrs":["203.0.113.170"],
		"egressIps":["203.0.113.171"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status: %d", resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out.ID
}

func TestDeleteOperatorNodeReturnsNoContentP442(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	nodeID := createOperatorNodeID(t, srvURL, token, "node-p442", "node-p442.example")

	resp := deleteOperatorNode(t, srvURL, token, nodeID)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes WHERE id = $1", nodeID).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Fatalf("row still exists")
	}
}

func TestDeleteOperatorNodeBumpsConfigEpochP859(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	nodeID := createOperatorNodeID(t, srvURL, token, "node-p859", "node-p859.example")
	resp := deleteOperatorNode(t, srvURL, token, nodeID)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore+1 {
		t.Fatalf("config_epoch: before=%d after=%d", epochBefore, epochAfter)
	}
}

func TestDeleteOperatorNodeNotFoundP443(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	keepID := createOperatorNodeID(t, srvURL, token, "node-keep-p443", "node-keep-p443.example")
	missingID := uuid.NewString()

	resp := deleteOperatorNode(t, srvURL, token, missingID)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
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
	if errBody.Error.Code != "not_found" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes WHERE id = $1", keepID).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("kept node missing")
	}
}

func TestDeleteOperatorNodeCustomerForbiddenP444(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "delete-node-cust@example.com")

	nodeID := createOperatorNodeID(t, srvURL, opToken, "node-p444", "node-p444.example")

	resp := deleteOperatorNode(t, srvURL, custToken, nodeID)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusForbidden {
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
	if errBody.Error.Code != "forbidden" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes WHERE id = $1", nodeID).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("node deleted")
	}
}
