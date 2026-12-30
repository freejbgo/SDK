package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func patchOperatorNode(t *testing.T, srvURL, token, nodeID string, body []byte) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPatch, srvURL+"/v1/operator/nodes/"+nodeID, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("patch: %v", err)
	}
	return resp
}

func TestPatchOperatorNodeUpdatesFields(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	createBody := []byte(`{
		"name":"patch-before",
		"host":"patch-node.example",
		"dialAddrs":["203.0.113.50"],
		"egressIps":["203.0.113.51"],
		"region":"cn-east",
		"isp":"unicom"
	}`)
	resp := postOperatorNode(t, srvURL, token, createBody)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status: %d body=%s", resp.StatusCode, raw)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	var epochBefore int64
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}
	var hostBefore string
	if err := pool.QueryRow(ctx, `SELECT host FROM access_nodes WHERE id = $1`, created.ID).Scan(&hostBefore); err != nil {
		t.Fatalf("host: %v", err)
	}

	patchBody := []byte(`{
		"name":"patch-after",
		"dialAddrs":["203.0.113.60"],
		"egressIps":["203.0.113.61"],
		"region":"cn-north",
		"isp":""
	}`)
	patchResp := patchOperatorNode(t, srvURL, token, created.ID, patchBody)
	patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusNoContent {
		t.Fatalf("patch status: %d", patchResp.StatusCode)
	}

	var name, region, isp string
	if err := pool.QueryRow(ctx, `SELECT name, region, isp FROM access_nodes WHERE id = $1`, created.ID).
		Scan(&name, &region, &isp); err != nil {
		t.Fatalf("row: %v", err)
	}
	if name != "patch-after" || region != "cn-north" || isp != "" {
		t.Fatalf("metadata: name=%q region=%q isp=%q", name, region, isp)
	}
	var hostAfter string
	if err := pool.QueryRow(ctx, `SELECT host FROM access_nodes WHERE id = $1`, created.ID).Scan(&hostAfter); err != nil {
		t.Fatalf("host after: %v", err)
	}
	if hostAfter != hostBefore {
		t.Fatalf("host changed: before %q after %q", hostBefore, hostAfter)
	}
	var dial string
	if err := pool.QueryRow(ctx, `SELECT host(addr) FROM node_dial_addresses WHERE node_id = $1 ORDER BY sort_order`, created.ID).
		Scan(&dial); err != nil {
		t.Fatalf("dial: %v", err)
	}
	if dial != "203.0.113.60" {
		t.Fatalf("dial: %q", dial)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, `SELECT config_epoch FROM system_settings WHERE id = 1`).Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch: before %d after %d", epochBefore, epochAfter)
	}
}

func TestPatchOperatorNodeNotFound(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)
	body := []byte(`{
		"name":"x",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"region":"cn",
		"isp":""
	}`)
	resp := patchOperatorNode(t, srvURL, token, "00000000-0000-0000-0000-000000000099", body)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
}

func TestPatchOperatorNodeNameTakenOther(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)

	first := []byte(`{
		"name":"node-a",
		"host":"a.example",
		"dialAddrs":["203.0.113.70"],
		"egressIps":["203.0.113.71"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, first)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create a: %d", resp.StatusCode)
	}
	var a struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &a)

	second := []byte(`{
		"name":"node-b",
		"host":"b.example",
		"dialAddrs":["203.0.113.80"],
		"egressIps":["203.0.113.81"],
		"region":"cn",
		"isp":""
	}`)
	resp = postOperatorNode(t, srvURL, token, second)
	raw, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create b: %d", resp.StatusCode)
	}
	var b struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &b)

	patchBody := []byte(`{
		"name":"node-a",
		"dialAddrs":["203.0.113.80"],
		"egressIps":["203.0.113.81"],
		"region":"cn",
		"isp":""
	}`)
	patchResp := patchOperatorNode(t, srvURL, token, b.ID, patchBody)
	raw, _ = io.ReadAll(patchResp.Body)
	patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusConflict {
		t.Fatalf("status: %d body=%s", patchResp.StatusCode, raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "name_taken" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
}

func TestPatchOperatorNodeSameNameAndDial(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)

	createBody := []byte(`{
		"name":"same-self",
		"host":"same-self.example",
		"dialAddrs":["203.0.113.55"],
		"egressIps":["203.0.113.56"],
		"region":"cn",
		"isp":"cmcc"
	}`)
	resp := postOperatorNode(t, srvURL, token, createBody)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create: %d", resp.StatusCode)
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &created)

	patchBody := []byte(`{
		"name":"same-self",
		"dialAddrs":["203.0.113.55"],
		"egressIps":["203.0.113.56"],
		"region":"cn-west",
		"isp":""
	}`)
	patchResp := patchOperatorNode(t, srvURL, token, created.ID, patchBody)
	patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusNoContent {
		t.Fatalf("patch status: %d", patchResp.StatusCode)
	}
}

func TestPatchOperatorNodeCustomerForbidden(t *testing.T) {
	_, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	custToken := registerCustomer(t, srvURL, "patch-forbid@example.com")

	createBody := []byte(`{
		"name":"cust-patch",
		"host":"cust-patch.example",
		"dialAddrs":["203.0.113.90"],
		"egressIps":["203.0.113.91"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, opToken, createBody)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create: %d", resp.StatusCode)
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &created)

	patchBody := []byte(`{
		"name":"hijack",
		"dialAddrs":["203.0.113.90"],
		"egressIps":["203.0.113.91"],
		"region":"cn",
		"isp":""
	}`)
	patchResp := patchOperatorNode(t, srvURL, custToken, created.ID, patchBody)
	patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusForbidden {
		t.Fatalf("status: %d", patchResp.StatusCode)
	}
}