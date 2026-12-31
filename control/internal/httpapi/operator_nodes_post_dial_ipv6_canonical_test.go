package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestPostOperatorNodeStoresCanonicalDialAddrs6WithDualStackLists(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p333",
		"host":"node-p333.example",
		"dialAddrs":["203.0.113.20"],
		"egressIps":["203.0.113.21"],
		"dialAddrs6":["2001:0DB8::1"],
		"egressIps6":["2001:db8::2"],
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

	stored := queryNodeV6Dial(t, pool, ctx, out.ID)
	if stored != "2001:db8::1" {
		t.Fatalf("host(v6 dial): %q", stored)
	}
}