package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPostOperatorNodeRejectsNullISP(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var nodesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	body := []byte(`{
		"name":"node-p352",
		"host":"node-p352.example",
		"dialAddrs":["203.0.113.80"],
		"egressIps":["203.0.113.81"],
		"region":"cn",
		"isp":null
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

func TestPostOperatorNodeAccepts32CodePointRegion(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	region := strings.Repeat("测", 32)
	body, err := json.Marshal(map[string]any{
		"name":      "node-p353",
		"host":      "node-p353.example",
		"dialAddrs": []string{"203.0.113.82"},
		"egressIps": []string{"203.0.113.83"},
		"region":    region,
		"isp":       "",
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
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

	var stored string
	if err := pool.QueryRow(ctx, "SELECT region FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("db: %v", err)
	}
	if stored != region {
		t.Fatalf("stored region: %q", stored)
	}
}

func TestPostOperatorNodeRejects33CodePointRegion(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var nodesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	region := strings.Repeat("测", 33)
	body, err := json.Marshal(map[string]any{
		"name":      "node-p354",
		"host":      "node-p354.example",
		"dialAddrs": []string{"203.0.113.84"},
		"egressIps": []string{"203.0.113.85"},
		"region":    region,
		"isp":       "",
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp := postOperatorNode(t, srvURL, token, body)
	raw, readErr := io.ReadAll(resp.Body)
	resp.Body.Close()
	if readErr != nil {
		t.Fatalf("read: %v", readErr)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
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

func TestPostOperatorNodeRejectsEmptyRegion(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var nodesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	body := []byte(`{
		"name":"node-p355",
		"host":"node-p355.example",
		"dialAddrs":["203.0.113.86"],
		"egressIps":["203.0.113.87"],
		"region":"",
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

func TestPostOperatorNodeAccepts32CodePointISP(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	isp := strings.Repeat("测", 32)
	body, err := json.Marshal(map[string]any{
		"name":      "node-p356",
		"host":      "node-p356.example",
		"dialAddrs": []string{"203.0.113.88"},
		"egressIps": []string{"203.0.113.89"},
		"region":    "cn",
		"isp":       isp,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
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

	var stored string
	if err := pool.QueryRow(ctx, "SELECT isp FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("db: %v", err)
	}
	if stored != isp {
		t.Fatalf("stored isp: %q", stored)
	}
}

func TestPostOperatorNodeRejects33CodePointISP(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var nodesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	isp := strings.Repeat("测", 33)
	body, err := json.Marshal(map[string]any{
		"name":      "node-p357",
		"host":      "node-p357.example",
		"dialAddrs": []string{"203.0.113.90"},
		"egressIps": []string{"203.0.113.91"},
		"region":    "cn",
		"isp":       isp,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp := postOperatorNode(t, srvURL, token, body)
	raw, readErr := io.ReadAll(resp.Body)
	resp.Body.Close()
	if readErr != nil {
		t.Fatalf("read: %v", readErr)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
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
