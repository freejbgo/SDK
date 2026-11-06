package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestPutInstanceRuleOriginHostLeadingSpace(t *testing.T) {
	assertPutOriginTrimmed(t, " origin.example.com")
}

func TestPutInstanceRuleOriginHostTrailingSpace(t *testing.T) {
	assertPutOriginTrimmed(t, "origin.example.com ")
}

func assertPutOriginTrimmed(t *testing.T, originHost string) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-trim"}`))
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

	body, err := json.Marshal(map[string]interface{}{
		"name":       "svc",
		"originHost": originHost,
		"originPort": 7000,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	put := putInstanceRule(t, srvURL, token, created.ID, rule.ID, body)
	defer put.Body.Close()
	if put.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(put.Body)
		t.Fatalf("status: %d body=%s", put.StatusCode, raw)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT origin_host FROM forward_rules WHERE id = $1", rule.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "origin.example.com" {
		t.Fatalf("origin_host: %q", stored)
	}
}
