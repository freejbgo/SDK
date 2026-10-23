package httpapi_test

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPostInstanceRuleRejectsMappedOriginMatchingNodeEgressIP6(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	insertTestAccessNodeAddrs(t, pool, ctx, "node-p245", "node-p245.example", "2001:db8::1", "2001:db8::2", "203.0.113.20", "203.0.113.21")

	create := postInstance(t, srvURL, token, []byte(`{"name":"map-egress6-conflict"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	assertRejectOriginWithExistingNode(t, pool, srvURL, token, created.ID, "::ffff:203.0.113.21")
}
