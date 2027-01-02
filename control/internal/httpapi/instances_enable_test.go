package httpapi_test

import (
	"bytes"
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
	resp, err := controlTestHTTPClient.Do(req)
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

func TestEnablePastDueActiveReturnsInstanceExpired(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"past-due-enable"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	past := time.Now().UTC().Add(-2 * time.Hour)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = $2 WHERE id = $1`, created.ID, past); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postEnableInstance(t, srvURL, token, created.ID)
	assertAPIError(t, resp, http.StatusConflict, "instance_expired")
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

func TestEnableOtherCustomerInstanceNotFound(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"foreign-disabled"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled' WHERE id = $1", created.ID); err != nil {
		t.Fatalf("update: %v", err)
	}

	var statusBefore string
	var expireBefore time.Time
	if err := pool.QueryRow(ctx, "SELECT status, expire_at FROM instances WHERE id = $1", created.ID).Scan(&statusBefore, &expireBefore); err != nil {
		t.Fatalf("row before: %v", err)
	}
	if statusBefore != "disabled" {
		t.Fatalf("status before: %q", statusBefore)
	}
	if !expireBefore.After(time.Now().UTC()) {
		t.Fatalf("expire_at not in future: %v", expireBefore)
	}

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"enable_other","email":"enable-other@example.com","password":"secret-12"}`)))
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

	assertAPINotFound(t, postEnableInstance(t, srvURL, regOut.Token, created.ID))

	var statusAfter string
	var expireAfter time.Time
	if err := pool.QueryRow(ctx, "SELECT status, expire_at FROM instances WHERE id = $1", created.ID).Scan(&statusAfter, &expireAfter); err != nil {
		t.Fatalf("row after: %v", err)
	}
	if statusAfter != "disabled" {
		t.Fatalf("status after: %q", statusAfter)
	}
	if !expireAfter.UTC().Equal(expireBefore.UTC()) {
		t.Fatalf("expire_at changed")
	}
}

func TestEnableAlreadyActiveInstanceReturnsNoContent(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"already-on"}`))
	defer create.Body.Close()
	var created struct {
		ID       string `json:"id"`
		ExpireAt string `json:"expireAt"`
		Status   string `json:"status"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.Status != "active" {
		t.Fatalf("status before: %q", created.Status)
	}

	var expireBefore time.Time
	if err := pool.QueryRow(ctx, "SELECT expire_at FROM instances WHERE id = $1", created.ID).Scan(&expireBefore); err != nil {
		t.Fatalf("expire before: %v", err)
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
		t.Fatalf("status after: %q", after.Status)
	}
	if after.ExpireAt != created.ExpireAt {
		t.Fatalf("expireAt changed")
	}

	var expireAfter time.Time
	if err := pool.QueryRow(ctx, "SELECT expire_at FROM instances WHERE id = $1", created.ID).Scan(&expireAfter); err != nil {
		t.Fatalf("expire after: %v", err)
	}
	if !expireAfter.UTC().Equal(expireBefore.UTC()) {
		t.Fatalf("expire_at in db changed")
	}
}

func TestEnableActivePastExpireAtReturnsNoContent(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"stale-active"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, "UPDATE instances SET expire_at = $2 WHERE id = $1", created.ID, past); err != nil {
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
	if !expireAt.UTC().Equal(past) {
		t.Fatalf("expire_at: %v", expireAt)
	}
}
