package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func postRevokeInstanceKey(t *testing.T, srvURL, token, instanceID, keyID string) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/instances/"+instanceID+"/keys/"+keyID+"/revoke", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	return resp
}

func TestRevokeInstanceKeySetsRevokedAt(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"revoke-me"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	post := postInstanceKeys(t, srvURL, token, created.ID)
	defer post.Body.Close()
	var keyOut struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(post.Body).Decode(&keyOut); err != nil {
		t.Fatalf("decode key: %v", err)
	}

	var before *time.Time
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&before); err != nil {
		t.Fatalf("before: %v", err)
	}
	if before != nil {
		t.Fatalf("already revoked")
	}

	resp := postRevokeInstanceKey(t, srvURL, token, created.ID, keyOut.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var after *time.Time
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&after); err != nil {
		t.Fatalf("after: %v", err)
	}
	if after == nil {
		t.Fatalf("revoked_at not set")
	}
}
