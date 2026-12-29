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
		"dialAddrs":["::ffff:203.0.113.10"],
		"egressIps":["203.0.113.41"],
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

	stored := queryNodeV4Dial(t, pool, ctx, out.ID)
	if stored != "203.0.113.10" {
		t.Fatalf("host(v4 dial): %q", stored)
	}
}
