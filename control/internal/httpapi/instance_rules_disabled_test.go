package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPostInstanceRuleDisabledInstanceInactive(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"disabled-rules"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled', expire_at = $2::timestamptz WHERE id = $1", created.ID, future); err != nil {
		t.Fatalf("update: %v", err)
	}

	var status, expire string
	if err := pool.QueryRow(ctx, "SELECT status, expire_at::text FROM instances WHERE id = $1", created.ID).Scan(&status, &expire); err != nil {
		t.Fatalf("row: %v", err)
	}
	if status != "disabled" {
		t.Fatalf("status: %q", status)
	}

	var rulesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&rulesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "instance_inactive" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if strings.Contains(string(raw), `"nodePort"`) {
		t.Fatalf("body contains rule fields: %s", raw)
	}

	var rulesAfter int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&rulesAfter); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if rulesAfter != rulesBefore {
		t.Fatalf("rules: before %d after %d", rulesBefore, rulesAfter)
	}
}
