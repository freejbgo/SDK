package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestPostInstanceRuleTrimsOriginHostnameWhitespace(t *testing.T) {
	assertOriginHostStored(t, " origin.example.com", "origin.example.com", testOriginTrimLocalPortA)
	assertOriginHostStored(t, "origin.example.com ", "origin.example.com", testOriginTrimLocalPortB)
}

func assertOriginHostStored(t *testing.T, requestHost, want string, localPort int) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"host-trim"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	body, err := json.Marshal(map[string]interface{}{
		"name":       "game",
		"localPort":  localPort,
		"originHost": requestHost,
		"originPort": 7000,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp := postInstanceRule(t, srvURL, token, created.ID, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d host=%q", resp.StatusCode, requestHost)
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
	if stored != want {
		t.Fatalf("origin_host: got %q want %q", stored, want)
	}
}
