package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestPostInstanceRuleStoresMappedPublicIPv4Origin(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"mapped-public"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"::ffff:203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode out: %v", err)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT origin_host FROM forward_rules WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "203.0.113.10" {
		t.Fatalf("origin_host: %q", stored)
	}
}
