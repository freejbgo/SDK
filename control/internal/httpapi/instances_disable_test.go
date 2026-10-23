package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func postDisableInstance(t *testing.T, srvURL, token, id string) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/instances/"+id+"/disable", nil)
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

func TestDisableActiveInstanceSetsDisabledPreservesExpireAt(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"live"}`))
	defer create.Body.Close()
	if create.StatusCode != http.StatusOK {
		t.Fatalf("create: %d", create.StatusCode)
	}
	var created struct {
		ID       string `json:"id"`
		Status   string `json:"status"`
		ExpireAt string `json:"expireAt"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	if created.Status != "active" {
		t.Fatalf("status before: %q", created.Status)
	}

	var expireBefore time.Time
	if err := pool.QueryRow(ctx, "SELECT expire_at FROM instances WHERE id = $1", created.ID).Scan(&expireBefore); err != nil {
		t.Fatalf("expire before: %v", err)
	}

	disable := postDisableInstance(t, srvURL, token, created.ID)
	defer disable.Body.Close()
	if disable.StatusCode != http.StatusNoContent {
		t.Fatalf("disable: %d", disable.StatusCode)
	}

	get := getInstanceByID(t, srvURL, token, created.ID)
	defer get.Body.Close()
	if get.StatusCode != http.StatusOK {
		t.Fatalf("get: %d", get.StatusCode)
	}
	var after struct {
		Status   string `json:"status"`
		ExpireAt string `json:"expireAt"`
	}
	if err := json.NewDecoder(get.Body).Decode(&after); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	if after.Status != "disabled" {
		t.Fatalf("status after: %q", after.Status)
	}
	if after.ExpireAt != created.ExpireAt {
		t.Fatalf("expireAt changed: before %q after %q", created.ExpireAt, after.ExpireAt)
	}

	var expireAfter time.Time
	if err := pool.QueryRow(ctx, "SELECT expire_at FROM instances WHERE id = $1", created.ID).Scan(&expireAfter); err != nil {
		t.Fatalf("expire after: %v", err)
	}
	if !expireAfter.UTC().Equal(expireBefore.UTC()) {
		t.Fatalf("expire_at in db changed")
	}
}
