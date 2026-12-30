package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

func TestPutInstanceRuleOtherCustomerNotFound(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"victim-put"}`))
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

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"put_other","email":"put-other@example.com","password":"secret-12"}`)))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer regResp.Body.Close()
	var regOut struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(regResp.Body).Decode(&regOut); err != nil {
		t.Fatalf("decode reg: %v", err)
	}

	putBody := []byte(`{"name":"svc","originHost":"origin.example.com","originPort":7000}`)
	put := putInstanceRule(t, srvURL, regOut.Token, created.ID, rule.ID, putBody)
	assertAPINotFound(t, put)

	var stored string
	if err := pool.QueryRow(ctx, "SELECT origin_host FROM forward_rules WHERE id = $1", rule.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "origin-9f3c.example" {
		t.Fatalf("origin_host: %q", stored)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed: %d -> %d", epochBefore, epochAfter)
	}
}
