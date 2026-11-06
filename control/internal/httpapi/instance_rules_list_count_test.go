package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestListInstanceRulesReturnsAllWithoutNextCursor(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET page_size = 10 WHERE id = 1"); err != nil {
		t.Fatalf("page_size: %v", err)
	}

	create := postInstance(t, srvURL, token, []byte(`{"name":"many-rules"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	for i := 0; i < 21; i++ {
		body, err := json.Marshal(map[string]interface{}{
			"name":       "r",
			"localPort":  testLocalRulePort0 + i,
			"originHost": "203.0.113.10",
			"originPort": 7000,
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		resp := postInstanceRule(t, srvURL, token, created.ID, body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %d: %d", i, resp.StatusCode)
		}
	}

	list := getInstanceRules(t, srvURL, token, created.ID)
	defer list.Body.Close()
	raw, err := io.ReadAll(list.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(raw), "nextCursor") {
		t.Fatalf("unexpected nextCursor in body: %s", raw)
	}
	var out struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 21 {
		t.Fatalf("items: %d", len(out.Items))
	}
}
