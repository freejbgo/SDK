package httpapi_test

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPostInstanceRuleRejectsOriginMatchingNodeEgressIP6CaseVariant(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	insertTestAccessNodeAddrs(t, pool, ctx, "node-egress6-case-p243", "egress6-case.example", "203.0.113.10", "203.0.113.11", "2001:db8::1", "2001:db8::2")

	create := postInstance(t, srvURL, token, []byte(`{"name":"egress6-case-conflict"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	assertRejectOriginWithExistingNode(t, pool, srvURL, token, created.ID, "2001:0DB8::2")
}
