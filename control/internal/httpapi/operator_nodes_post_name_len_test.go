package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestPostOperatorNodeAccepts64CodePointName(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	name := strings.Repeat("测", 64)
	body, err := json.Marshal(map[string]string{
		"name":     name,
		"host":     "node-p294.example",
		"dialAddr": "203.0.113.30",
		"egressIp": "203.0.113.31",
		"region":   "cn",
		"isp":      "",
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
	if err := pool.QueryRow(ctx, "SELECT name FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("db: %v", err)
	}
	if stored != name {
		t.Fatalf("stored name: %q", stored)
	}
}
