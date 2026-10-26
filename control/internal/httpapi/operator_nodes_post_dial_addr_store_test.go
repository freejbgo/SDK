package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestPostOperatorNodeStoresUnmappedDialAddr(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p332",
		"host":"node-p332.example",
		"dialAddr":"::ffff:203.0.113.10",
		"egressIp":"203.0.113.41",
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
	if err := pool.QueryRow(ctx, "SELECT host(dial_addr) FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "203.0.113.10" {
		t.Fatalf("host(dial_addr): %q", stored)
	}
}
