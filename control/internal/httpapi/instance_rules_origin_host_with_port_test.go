package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestPostInstanceRuleStripsOriginHostPort(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"host-port"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(
		`{"name":"111","localPort":5000,"originHost":"11.11.11.11:3000","originPort":3000}`,
	)))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		OriginHost string `json:"originHost"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode out: %v", err)
	}
	if out.OriginHost != "11.11.11.11" {
		t.Fatalf("originHost: %q", out.OriginHost)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT origin_host FROM forward_rules WHERE instance_id = $1", created.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "11.11.11.11" {
		t.Fatalf("stored origin_host: %q", stored)
	}
}