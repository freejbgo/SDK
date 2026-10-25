package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestRevokeInstanceKeyOperatorForbidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "revoke-op@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "revoke-key")

	post := postInstanceKeys(t, srvURL, custToken, instanceID)
	defer post.Body.Close()
	var keyOut struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(post.Body).Decode(&keyOut); err != nil {
		t.Fatalf("decode key: %v", err)
	}

	resp := postRevokeInstanceKey(t, srvURL, opToken, instanceID, keyOut.ID)
	assertAPIError(t, resp, http.StatusForbidden, "forbidden")

	var revoked interface{}
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&revoked); err != nil {
		t.Fatalf("row: %v", err)
	}
	if revoked != nil {
		t.Fatalf("revoked_at set: %v", revoked)
	}
}
