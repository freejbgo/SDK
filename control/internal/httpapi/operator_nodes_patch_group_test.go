package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestPatchOperatorNodeNodeGroup(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	groupID := postOperatorNodeGroup(t, srvURL, opToken, "patch-grp-ded")

	createBody := []byte(`{
		"name":"patch-grp-node",
		"host":"patch-grp-node.example",
		"dialAddrs":["203.0.113.88"],
		"egressIps":["203.0.113.89"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, opToken, createBody)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create: %d body=%s", resp.StatusCode, raw)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	patchBody := []byte(`{
		"name":"patch-grp-node",
		"dialAddrs":["203.0.113.88"],
		"egressIps":["203.0.113.89"],
		"region":"cn",
		"isp":"",
		"nodeGroupId":"` + groupID + `"
	}`)
	patchResp := patchOperatorNode(t, srvURL, opToken, created.ID, patchBody)
	patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusNoContent {
		t.Fatalf("patch status: %d", patchResp.StatusCode)
	}

	var stored string
	if err := pool.QueryRow(ctx, `SELECT node_group_id::text FROM access_nodes WHERE id = $1`, created.ID).Scan(&stored); err != nil {
		t.Fatalf("query: %v", err)
	}
	if stored != groupID {
		t.Fatalf("node_group_id: got %q want %q", stored, groupID)
	}
}