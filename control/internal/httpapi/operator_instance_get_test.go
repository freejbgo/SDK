package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func getOperatorInstance(t *testing.T, srvURL, opToken, id string) (*http.Response, []byte) {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/operator/instances/"+id, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, raw
}

func TestGetOperatorInstanceIncludesNodeGroupId(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "o-get@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "get-detail")

	resp, raw := getOperatorInstance(t, srvURL, opToken, instanceID)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get: %d body=%s", resp.StatusCode, raw)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, ok := out["nodeGroupId"]; !ok {
		t.Fatalf("missing nodeGroupId: %s", raw)
	}
	if string(out["nodeGroupId"]) != "null" {
		t.Fatalf("nodeGroupId: %s", out["nodeGroupId"])
	}

	groupID := postOperatorNodeGroup(t, srvURL, opToken, "detail-group")
	patchBody, _ := json.Marshal(map[string]string{"nodeGroupId": groupID})
	patchResp, _ := patchOperatorInstance(t, srvURL, opToken, instanceID, patchBody)
	if patchResp.StatusCode != http.StatusOK {
		t.Fatalf("patch group: %d", patchResp.StatusCode)
	}

	resp2, raw2 := getOperatorInstance(t, srvURL, opToken, instanceID)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("get after patch: %d body=%s", resp2.StatusCode, raw2)
	}
	var detail struct {
		NodeGroupID *string `json:"nodeGroupId"`
	}
	if err := json.Unmarshal(raw2, &detail); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if detail.NodeGroupID == nil || *detail.NodeGroupID != groupID {
		t.Fatalf("nodeGroupId: %+v want %q", detail.NodeGroupID, groupID)
	}

	var stored *uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT node_group_id FROM instances WHERE id = $1`, uuid.MustParse(instanceID)).Scan(&stored); err != nil {
		t.Fatalf("db: %v", err)
	}
	if stored == nil || stored.String() != groupID {
		t.Fatalf("db node_group_id mismatch")
	}
}