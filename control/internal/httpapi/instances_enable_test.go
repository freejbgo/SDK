package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func postEnableInstance(t *testing.T, srvURL, token, id string) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/instances/"+id+"/enable", nil)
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

func TestEnableExpiredInstanceWithPastExpireAtRejected(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"expired-enable"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired', expire_at = $2 WHERE id = $1", created.ID, past); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postEnableInstance(t, srvURL, token, created.ID)
	assertAPIError(t, resp, http.StatusConflict, "instance_expired")

	var status string
	var expireAt time.Time
	if err := pool.QueryRow(ctx, "SELECT status, expire_at FROM instances WHERE id = $1", created.ID).Scan(&status, &expireAt); err != nil {
		t.Fatalf("row: %v", err)
	}
	if status != "expired" {
		t.Fatalf("status: %q", status)
	}
	if !expireAt.UTC().Equal(past) {
		t.Fatalf("expire_at: %v", expireAt)
	}
}

func TestEnableDisabledPastExpireAtRejected(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"disabled-old"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled', expire_at = $2 WHERE id = $1", created.ID, past); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postEnableInstance(t, srvURL, token, created.ID)
	assertAPIError(t, resp, http.StatusConflict, "instance_expired")

	var status string
	var expireAt time.Time
	if err := pool.QueryRow(ctx, "SELECT status, expire_at FROM instances WHERE id = $1", created.ID).Scan(&status, &expireAt); err != nil {
		t.Fatalf("row: %v", err)
	}
	if status != "disabled" {
		t.Fatalf("status: %q", status)
	}
	if !expireAt.UTC().Equal(past) {
		t.Fatalf("expire_at: %v", expireAt)
	}
}

func TestEnableExpiredWithFutureExpireAtSetsActive(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"renewed"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired', expire_at = $2 WHERE id = $1", created.ID, future); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postEnableInstance(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("enable: %d", resp.StatusCode)
	}

	var status string
	var expireAt time.Time
	if err := pool.QueryRow(ctx, "SELECT status, expire_at FROM instances WHERE id = $1", created.ID).Scan(&status, &expireAt); err != nil {
		t.Fatalf("row: %v", err)
	}
	if status != "active" {
		t.Fatalf("status: %q", status)
	}
	if !expireAt.UTC().Equal(future) {
		t.Fatalf("expire_at: %v", expireAt)
	}
}

func TestEnableDisabledInstanceSetsActivePreservesExpireAt(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"paused-live"}`))
	defer create.Body.Close()
	var created struct {
		ID       string `json:"id"`
		ExpireAt string `json:"expireAt"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled' WHERE id = $1", created.ID); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postEnableInstance(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("enable: %d", resp.StatusCode)
	}

	get := getInstanceByID(t, srvURL, token, created.ID)
	defer get.Body.Close()
	var after struct {
		Status   string `json:"status"`
		ExpireAt string `json:"expireAt"`
	}
	if err := json.NewDecoder(get.Body).Decode(&after); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	if after.Status != "active" {
		t.Fatalf("status: %q", after.Status)
	}
	if after.ExpireAt != created.ExpireAt {
		t.Fatalf("expireAt changed: %q -> %q", created.ExpireAt, after.ExpireAt)
	}
}
