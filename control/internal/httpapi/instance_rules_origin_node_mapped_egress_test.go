package httpapi_test

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPostInstanceRuleRejectsMappedOriginMatchingNodeEgressIP(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	insertTestAccessNode(t, pool, ctx, "node-map-egress-p238", "map-egress.example", "203.0.113.10", "203.0.113.11")

	create := postInstance(t, srvURL, token, []byte(`{"name":"map-egress-conflict"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	assertRejectOriginWithExistingNode(t, pool, srvURL, token, created.ID, "::ffff:203.0.113.11")
}
