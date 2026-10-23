package httpapi_test

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPostInstanceRuleRejectsOriginMatchingNodeDialAddr6(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	insertTestAccessNodeAddrs(t, pool, ctx, "node-dial6-p240", "dial6.example", "203.0.113.10", "203.0.113.11", "2001:db8::1", "")

	create := postInstance(t, srvURL, token, []byte(`{"name":"dial6-conflict"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	assertRejectOriginWithExistingNode(t, pool, srvURL, token, created.ID, "2001:db8::1")
}
