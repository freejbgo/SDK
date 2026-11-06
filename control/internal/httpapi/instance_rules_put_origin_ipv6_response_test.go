package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestPutInstanceRuleOriginIPv6ResponseText(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-ipv6-resp"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	instanceID, err := uuid.Parse(created.ID)
	if err != nil {
		t.Fatalf("parse instance: %v", err)
	}

	ruleID := uuid.New()
	_, err = pool.Exec(ctx, `
		INSERT INTO forward_rules (id, instance_id, name, local_port, node_port, origin_host, origin_port)
		VALUES ($1, $2, 'svc', testLocalRulePort0, testGlobalLimitNodePortBase, '2001:db8::1', 7000)
	`, ruleID, instanceID)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	putBody := []byte(`{"name":"svc","originHost":"2001:db8::1","originPort":7000}`)
	put := putInstanceRule(t, srvURL, token, created.ID, ruleID.String(), putBody)
	defer put.Body.Close()
	if put.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(put.Body)
		t.Fatalf("status: %d body=%s", put.StatusCode, raw)
	}
	var out struct {
		OriginHost string `json:"originHost"`
	}
	if err := json.NewDecoder(put.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.OriginHost != "2001:db8::1" {
		t.Fatalf("originHost: %q", out.OriginHost)
	}
}
