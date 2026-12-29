package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestPostOperatorNodeTrimsHostWhitespace(t *testing.T) {
	assertOperatorNodeHostStored(t, " node.example.com", "node.example.com", "node-p315a", 240, 241)
	assertOperatorNodeHostStored(t, "node.example.com ", "node.example.com", "node-p315b", 242, 243)
}

func assertOperatorNodeHostStored(t *testing.T, requestHost, want, nodeName string, dialLast, egressLast int) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := fmt.Appendf(nil, `{
		"name":%q,
		"host":%q,
		"dialAddrs":["203.0.113.%d"],
		"egressIps":["203.0.113.%d"],
		"region":"cn",
		"isp":""
	}`, nodeName, requestHost, dialLast, egressLast)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d host=%q", resp.StatusCode, requestHost)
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
	if stored != want {
		t.Fatalf("host: got %q want %q", stored, want)
	}
}
