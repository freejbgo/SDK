package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func nodeHostName253Chars() string {
	a63 := strings.Repeat("a", 63)
	a61 := strings.Repeat("a", 61)
	return a63 + "." + a63 + "." + a63 + "." + a61
}

func nodeHostName254Chars() string {
	a63 := strings.Repeat("a", 63)
	a62 := strings.Repeat("a", 62)
	return a63 + "." + a63 + "." + a63 + "." + a62
}

func TestPostOperatorNodeAcceptsHostname253Chars(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	host := nodeHostName253Chars()
	if len(host) != 253 {
		t.Fatalf("host len: %d", len(host))
	}
	body, err := json.Marshal(map[string]any{
		"name":      "node-p309",
		"host":      host,
		"dialAddrs": []string{"203.0.113.180"},
		"egressIps": []string{"203.0.113.181"},
		"region":    "cn",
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
	if out.ID == "" {
		t.Fatal("missing id")
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != host {
		t.Fatalf("host: %q", stored)
	}
}

func TestPostOperatorNodeRejectsHostname254Chars(t *testing.T) {
	host := nodeHostName254Chars()
	if len(host) != 254 {
		t.Fatalf("host len: %d", len(host))
	}
	rejectOperatorNodeHost(t, host, "node-p310", 190, 191)
}
