package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestPostInstanceRuleActivePastExpireAtSucceeds(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"stale-active-rules"}`))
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

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.NodePort < testForwardNodePortMin || out.NodePort > testForwardNodePortMax {
		t.Fatalf("nodePort: %d", out.NodePort)
	}

	var status string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", created.ID).Scan(&status); err != nil {
		t.Fatalf("status: %v", err)
	}
	if status != "active" {
		t.Fatalf("instance status: %q", status)
	}
}
