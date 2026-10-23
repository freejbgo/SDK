package httpapi_test

import (
	"bytes"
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

func TestRevokeOtherCustomerInstanceKeyNotFound(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"victim-key"}`))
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

	regResp, err := http.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"email":"revoke-other@example.com","password":"secret-12"}`)))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer regResp.Body.Close()
	var regOut struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(regResp.Body).Decode(&regOut); err != nil {
		t.Fatalf("decode reg: %v", err)
	}

	assertAPINotFound(t, postRevokeInstanceKey(t, srvURL, regOut.Token, created.ID, keyOut.ID))

	var revoked *time.Time
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&revoked); err != nil {
		t.Fatalf("row: %v", err)
	}
	if revoked != nil {
		t.Fatalf("key was revoked")
	}
}

func TestRevokeMissingInstanceKeyNotFound(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"keep-key"}`))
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

	missing := "00000000-0000-4000-8000-000000000001"
	assertAPINotFound(t, postRevokeInstanceKey(t, srvURL, token, created.ID, missing))

	var revoked *time.Time
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&revoked); err != nil {
		t.Fatalf("row: %v", err)
	}
	if revoked != nil {
		t.Fatalf("existing key revoked")
	}
}

func TestRevokeInstanceKeyAgainPreservesRevokedAt(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"double-revoke"}`))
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

	first := postRevokeInstanceKey(t, srvURL, token, created.ID, keyOut.ID)
	first.Body.Close()
	if first.StatusCode != http.StatusNoContent {
		t.Fatalf("first: %d", first.StatusCode)
	}

	var afterFirst time.Time
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&afterFirst); err != nil {
		t.Fatalf("after first: %v", err)
	}

	second := postRevokeInstanceKey(t, srvURL, token, created.ID, keyOut.ID)
	second.Body.Close()
	if second.StatusCode != http.StatusNoContent {
		t.Fatalf("second: %d", second.StatusCode)
	}

	var afterSecond time.Time
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&afterSecond); err != nil {
		t.Fatalf("after second: %v", err)
	}
	if !afterSecond.UTC().Equal(afterFirst.UTC()) {
		t.Fatalf("revoked_at changed")
	}
}

func TestRevokeKeyOnExpiredInstanceSucceeds(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"expired-revoke"}`))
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

	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired', expire_at = $2::timestamptz WHERE id = $1", created.ID, future); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postRevokeInstanceKey(t, srvURL, token, created.ID, keyOut.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var revoked *time.Time
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&revoked); err != nil {
		t.Fatalf("row: %v", err)
	}
	if revoked == nil {
		t.Fatalf("revoked_at not set")
	}
}

func TestRevokeKeyOnDisabledInstanceSucceeds(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"disabled-revoke"}`))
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

	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled' WHERE id = $1", created.ID); err != nil {
		t.Fatalf("disable: %v", err)
	}

	resp := postRevokeInstanceKey(t, srvURL, token, created.ID, keyOut.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var revoked *time.Time
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&revoked); err != nil {
		t.Fatalf("row: %v", err)
	}
	if revoked == nil {
		t.Fatalf("revoked_at not set")
	}
}

func TestRevokeKeyOnExpiredInstanceSucceeds(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"expired-revoke"}`))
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

	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired', expire_at = $2::timestamptz WHERE id = $1", created.ID, future); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postRevokeInstanceKey(t, srvURL, token, created.ID, keyOut.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var revoked *time.Time
	if err := pool.QueryRow(ctx, "SELECT revoked_at FROM instance_keys WHERE id = $1", keyOut.ID).Scan(&revoked); err != nil {
		t.Fatalf("row: %v", err)
	}
	if revoked == nil {
		t.Fatalf("revoked_at not set")
	}
}
