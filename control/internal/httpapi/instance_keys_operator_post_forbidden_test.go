package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPostInstanceKeysOperatorForbidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "keys-post-op@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "keys-post")

	var keysBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instance_keys").Scan(&keysBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	resp := postInstanceKeys(t, srvURL, opToken, instanceID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(raw), `"key"`) {
		t.Fatalf("body contains key: %s", raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "forbidden" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var keysAfter int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instance_keys").Scan(&keysAfter); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if keysAfter != keysBefore {
		t.Fatalf("keys: before=%d after=%d", keysBefore, keysAfter)
	}
}
