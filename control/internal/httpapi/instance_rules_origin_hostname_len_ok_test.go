package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func originHostName253Chars() string {
	a63 := strings.Repeat("a", 63)
	a61 := strings.Repeat("a", 61)
	return a63 + "." + a63 + "." + a63 + "." + a61
}

func TestPostInstanceRuleAcceptsOriginHostname253Chars(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"host-253"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	host := originHostName253Chars()
	if len(host) != 253 {
		t.Fatalf("host len: %d", len(host))
	}
	body, err := json.Marshal(map[string]interface{}{
		"name":       "game",
		"localPort":  testLocalRulePort0,
		"originHost": host,
		"originPort": 7000,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp := postInstanceRule(t, srvURL, token, created.ID, body)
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
	if stored != host {
		t.Fatalf("origin_host: %q", stored)
	}
}
