package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestPostOperatorNodeStoresCanonicalDialAddrIPv6WithSecondPair(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body, err := json.Marshal(map[string]string{
		"name":       "node-p333",
		"host":       "node-p333.example",
		"dialAddr":   "2001:0DB8::1",
		"egressIp":   "2001:db8::2",
		"dialAddr6":  "203.0.113.20",
		"egressIp6":  "203.0.113.21",
		"region":     "cn",
		"isp":        "",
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
	if out.ID == "" {
		t.Fatal("missing id")
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host(dial_addr) FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "2001:db8::1" {
		t.Fatalf("host(dial_addr): %q", stored)
	}
}
