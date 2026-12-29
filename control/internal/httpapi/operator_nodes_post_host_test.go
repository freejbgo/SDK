package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPostOperatorNodeRejectsIPHost(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var nodesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	body := []byte(`{
		"name":"node-p298",
		"host":"203.0.113.10",
		"dialAddrs":["203.0.113.70"],
		"egressIps":["203.0.113.71"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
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
	if errBody.Error.Code != "invalid_body" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if strings.Contains(string(raw), "serverKeyPem") {
		t.Fatalf("body contains serverKeyPem: %s", raw)
	}

	var nodesAfter int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesAfter); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if nodesAfter != nodesBefore {
		t.Fatalf("access_nodes count: before %d after %d", nodesBefore, nodesAfter)
	}
}

func TestPostOperatorNodeRejectsIPHostTrailingDot(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var nodesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	body := []byte(`{
		"name":"node-p299",
		"host":"203.0.113.10.",
		"dialAddrs":["203.0.113.80"],
		"egressIps":["203.0.113.81"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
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
	if errBody.Error.Code != "invalid_body" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if strings.Contains(string(raw), "serverKeyPem") {
		t.Fatalf("body contains serverKeyPem: %s", raw)
	}

	var nodesAfter int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesAfter); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if nodesAfter != nodesBefore {
		t.Fatalf("access_nodes count: before %d after %d", nodesBefore, nodesAfter)
	}
}

func TestPostOperatorNodeRejectsIPv6Host(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var nodesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	body := []byte(`{
		"name":"node-p300",
		"host":"2001:db8::1",
		"dialAddrs":["203.0.113.90"],
		"egressIps":["203.0.113.91"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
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
	if errBody.Error.Code != "invalid_body" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if strings.Contains(string(raw), "serverKeyPem") {
		t.Fatalf("body contains serverKeyPem: %s", raw)
	}

	var nodesAfter int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesAfter); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if nodesAfter != nodesBefore {
		t.Fatalf("access_nodes count: before %d after %d", nodesBefore, nodesAfter)
	}
}

func TestPostOperatorNodeNormalizesHostname(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p301",
		"host":"Node.Example.com.",
		"dialAddrs":["203.0.113.100"],
		"egressIps":["203.0.113.101"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.ID == "" {
		t.Fatal("missing id")
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "node.example.com" {
		t.Fatalf("host: %q", stored)
	}
}

func TestPostOperatorNodeRejectsLocalhostHost(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var nodesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	body := []byte(`{
		"name":"node-p302",
		"host":"localhost",
		"dialAddrs":["203.0.113.110"],
		"egressIps":["203.0.113.111"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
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
	if errBody.Error.Code != "invalid_body" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if strings.Contains(string(raw), "serverKeyPem") {
		t.Fatalf("body contains serverKeyPem: %s", raw)
	}

	var nodesAfter int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesAfter); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if nodesAfter != nodesBefore {
		t.Fatalf("access_nodes count: before %d after %d", nodesBefore, nodesAfter)
	}
}
