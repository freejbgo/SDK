package httpapi_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func createOperatorNodeWithSecret(t *testing.T, srvURL, token, name, host string) (id, secret string) {
	t.Helper()
	body := []byte(`{
		"name":"` + name + `",
		"host":"` + host + `",
		"dialAddrs":["203.0.113.180"],
		"egressIps":["203.0.113.181"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status: %d", resp.StatusCode)
	}
	var out struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out.ID, out.Secret
}

func postNodeHeartbeat(t *testing.T, srvURL, secret, contentType string, body []byte, setSecretHeader bool) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/node/heartbeat", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if setSecretHeader {
		req.Header.Set("X-Node-Secret", secret)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post heartbeat: %v", err)
	}
	return resp
}

func validHeartbeatJSON() []byte {
	return []byte(fmt.Sprintf(`{"configEpoch":1,"gostOk":true,"listeningPorts":[%d],"spkiSha256":""}`, testNodePortA))
}

func assertLastHeartbeatNullTwoPlaces(t *testing.T, pool *pgxpool.Pool, ctx context.Context, srvURL, opToken, nodeID string) {
	t.Helper()
	var dbVal sql.NullTime
	if err := pool.QueryRow(ctx, "SELECT last_heartbeat_at FROM access_nodes WHERE id = $1", nodeID).Scan(&dbVal); err != nil {
		t.Fatalf("db heartbeat: %v", err)
	}
	if dbVal.Valid {
		t.Fatalf("db last_heartbeat_at set: %v", dbVal.Time)
	}

	raw, status := getOperatorNodes(t, srvURL, opToken)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			ID              string          `json:"id"`
			LastHeartbeatAt json.RawMessage `json:"lastHeartbeatAt"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	for _, item := range list.Items {
		if item.ID != nodeID {
			continue
		}
		if string(item.LastHeartbeatAt) != "null" {
			t.Fatalf("list lastHeartbeatAt: %s", item.LastHeartbeatAt)
		}
		return
	}
	t.Fatal("node missing from list")
}

func assertLastHeartbeatUpdatedTwoPlaces(t *testing.T, pool *pgxpool.Pool, ctx context.Context, srvURL, opToken, nodeID string) {
	t.Helper()
	var dbVal sql.NullTime
	if err := pool.QueryRow(ctx, "SELECT last_heartbeat_at FROM access_nodes WHERE id = $1", nodeID).Scan(&dbVal); err != nil {
		t.Fatalf("db heartbeat: %v", err)
	}
	if !dbVal.Valid {
		t.Fatal("db last_heartbeat_at null")
	}

	raw, status := getOperatorNodes(t, srvURL, opToken)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			ID              string          `json:"id"`
			LastHeartbeatAt json.RawMessage `json:"lastHeartbeatAt"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	for _, item := range list.Items {
		if item.ID != nodeID {
			continue
		}
		if string(item.LastHeartbeatAt) == "null" {
			t.Fatal("list lastHeartbeatAt still null")
		}
		return
	}
	t.Fatal("node missing from list")
}

func TestNodeHeartbeatWrongSecretPlainContentTypeP449(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	_, secret := createOperatorNodeWithSecret(t, srvURL, token, "node-p449", "node-p449.example")
	nodeID := mustNodeIDByName(t, pool, ctx, "node-p449")

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)

	resp := postNodeHeartbeat(t, srvURL, secret+"wrong", "text/plain", validHeartbeatJSON(), true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	if resp.StatusCode == http.StatusUnsupportedMediaType {
		t.Fatal("must not be 415")
	}

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)
}

func mustNodeIDByName(t *testing.T, pool *pgxpool.Pool, ctx context.Context, name string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(ctx, "SELECT id FROM access_nodes WHERE name = $1", name).Scan(&id); err != nil {
		t.Fatalf("node id: %v", err)
	}
	return id
}

func TestNodeHeartbeatWrongSecretInvalidBodyStill401P450(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	_, secret := createOperatorNodeWithSecret(t, srvURL, token, "node-p450", "node-p450.example")
	nodeID := mustNodeIDByName(t, pool, ctx, "node-p450")

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)

	body := []byte(fmt.Sprintf(`{"configEpoch":1,"gostOk":"true","listeningPorts":[%d],"spkiSha256":""}`, testNodePortA))
	resp := postNodeHeartbeat(t, srvURL, secret+"x", "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	if resp.StatusCode == http.StatusBadRequest {
		t.Fatal("must not be 400")
	}
	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)
}

func TestNodeHeartbeatMissingSecretHeaderP451(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	createOperatorNodeWithSecret(t, srvURL, token, "node-p451", "node-p451.example")
	nodeID := mustNodeIDByName(t, pool, ctx, "node-p451")

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)

	body := []byte(fmt.Sprintf(`{"configEpoch":1,"gostOk":"true","listeningPorts":[%d],"spkiSha256":""}`, testNodePortA))
	resp := postNodeHeartbeat(t, srvURL, "", "application/json", body, false)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)
}

func TestNodeHeartbeatEmptySecretHeaderP452(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	createOperatorNodeWithSecret(t, srvURL, token, "node-p452", "node-p452.example")
	nodeID := mustNodeIDByName(t, pool, ctx, "node-p452")

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)

	body := []byte(fmt.Sprintf(`{"configEpoch":1,"gostOk":"true","listeningPorts":[%d],"spkiSha256":""}`, testNodePortA))
	resp := postNodeHeartbeat(t, srvURL, "", "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)
}

func TestNodeHeartbeatMissingSecretPlainContentTypeP453(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	createOperatorNodeWithSecret(t, srvURL, token, "node-p453", "node-p453.example")
	nodeID := mustNodeIDByName(t, pool, ctx, "node-p453")

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)

	resp := postNodeHeartbeat(t, srvURL, "", "text/plain", validHeartbeatJSON(), false)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	if resp.StatusCode == http.StatusUnsupportedMediaType {
		t.Fatal("must not be 415")
	}
	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)
}

func TestNodeHeartbeatEmptySecretPlainContentTypeP454(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	createOperatorNodeWithSecret(t, srvURL, token, "node-p454", "node-p454.example")
	nodeID := mustNodeIDByName(t, pool, ctx, "node-p454")

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)

	resp := postNodeHeartbeat(t, srvURL, "", "text/plain", validHeartbeatJSON(), true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	if resp.StatusCode == http.StatusUnsupportedMediaType {
		t.Fatal("must not be 415")
	}
	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)
}

func TestNodeHeartbeatCorrectSecretPlainContentType415P455(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	_, secret := createOperatorNodeWithSecret(t, srvURL, token, "node-p455", "node-p455.example")
	nodeID := mustNodeIDByName(t, pool, ctx, "node-p455")

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)

	resp := postNodeHeartbeat(t, srvURL, secret, "text/plain", validHeartbeatJSON(), true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)
}

func TestNodeHeartbeatJSONCharsetUpdatesHeartbeatP456(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	_, secret := createOperatorNodeWithSecret(t, srvURL, token, "node-p456", "node-p456.example")
	nodeID := mustNodeIDByName(t, pool, ctx, "node-p456")

	assertLastHeartbeatNullTwoPlaces(t, pool, ctx, srvURL, token, nodeID)

	resp := postNodeHeartbeat(t, srvURL, secret, "application/json; charset=utf-8", validHeartbeatJSON(), true)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertLastHeartbeatUpdatedTwoPlaces(t, pool, ctx, srvURL, token, nodeID)
}

func TestNodeHeartbeatValidBodyUpdatesFieldsP457(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	_, secret := createOperatorNodeWithSecret(t, srvURL, token, "node-p457", "node-p457.example")
	nodeID := mustNodeIDByName(t, pool, ctx, "node-p457")

	body := []byte(fmt.Sprintf(`{"configEpoch":3,"gostOk":false,"listeningPorts":[%d,%d],"spkiSha256":""}`, testNodePortB, testNodePortA))
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		ConfigEpoch int64 `json:"configEpoch"`
		Services    []any `json:"services"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Services == nil {
		t.Fatal("services missing")
	}
	if len(out.Services) != 0 {
		t.Fatalf("services: %v", out.Services)
	}

	var gostOK bool
	var ports []int
	var hb sql.NullTime
	if err := pool.QueryRow(ctx, "SELECT gost_ok, listen_ports, last_heartbeat_at FROM access_nodes WHERE id = $1", nodeID).
		Scan(&gostOK, &ports, &hb); err != nil {
		t.Fatalf("row: %v", err)
	}
	if !hb.Valid {
		t.Fatal("last_heartbeat_at null")
	}
	if gostOK {
		t.Fatal("gost_ok not updated")
	}
	if len(ports) != 2 || ports[0] != testNodePortA || ports[1] != testNodePortB {
		t.Fatalf("listen_ports: %v", ports)
	}
}
