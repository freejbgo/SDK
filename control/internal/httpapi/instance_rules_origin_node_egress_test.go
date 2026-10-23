package httpapi_test

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPostInstanceRuleRejectsOriginMatchingNodeEgressIP(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	insertTestAccessNode(t, pool, ctx, "node-egress-p239", "egress-node.example", "203.0.113.10", "203.0.113.11")

	create := postInstance(t, srvURL, token, []byte(`{"name":"egress-conflict"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	assertRejectOriginWithExistingNode(t, pool, srvURL, token, created.ID, "203.0.113.11")
}
