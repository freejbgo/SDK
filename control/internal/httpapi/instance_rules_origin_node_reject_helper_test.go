package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func assertRejectOriginWithExistingNode(t *testing.T, pool *pgxpool.Pool, srvURL, token, instanceID, originHost string) {
	ctx := context.Background()

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	body, err := json.Marshal(map[string]interface{}{
		"name":       "game",
		"localPort":  testLocalRulePort0,
		"originHost": originHost,
		"originPort": 7000,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp := postInstanceRule(t, srvURL, token, instanceID, body)
	assertOriginIsNode(t, resp)

	var ruleCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&ruleCount); err != nil {
		t.Fatalf("count: %v", err)
	}
	if ruleCount != 0 {
		t.Fatalf("forward_rules rows: %d", ruleCount)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed: %d -> %d", epochBefore, epochAfter)
	}
}

func assertOriginIsNode(t *testing.T, resp *http.Response) {
	t.Helper()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "origin_is_node" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
}
