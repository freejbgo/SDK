package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestPutInstanceRuleOriginIPv6CanonicalDB(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-ipv6"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"svc","localPort":%d,"originHost":"origin-9f3c.example","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	var rule struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rule); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	putBody := []byte(`{"name":"svc","originHost":"2001:0DB8::1","originPort":7000}`)
	put := putInstanceRule(t, srvURL, token, created.ID, rule.ID, putBody)
	defer put.Body.Close()
	if put.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(put.Body)
		t.Fatalf("status: %d body=%s", put.StatusCode, raw)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT origin_host FROM forward_rules WHERE id = $1", rule.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "2001:db8::1" {
		t.Fatalf("origin_host: %q", stored)
	}
}
