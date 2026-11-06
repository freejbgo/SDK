package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestPutInstanceRuleNoopStillBumpsConfigEpoch(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-noop"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"svc","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	var rule struct {
		ID        string `json:"id"`
		LocalPort int    `json:"localPort"`
		NodePort  int    `json:"nodePort"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rule); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	putBody := []byte(`{"name":"svc","originHost":"203.0.113.10","originPort":7000}`)
	put := putInstanceRule(t, srvURL, token, created.ID, rule.ID, putBody)
	defer put.Body.Close()
	if put.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(put.Body)
		t.Fatalf("status: %d body=%s", put.StatusCode, raw)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore+1 {
		t.Fatalf("config_epoch: before=%d after=%d", epochBefore, epochAfter)
	}

	var localPort, nodePort int
	if err := pool.QueryRow(ctx, "SELECT local_port, node_port FROM forward_rules WHERE id = $1", rule.ID).Scan(&localPort, &nodePort); err != nil {
		t.Fatalf("row: %v", err)
	}
	if localPort != rule.LocalPort || nodePort != rule.NodePort {
		t.Fatalf("ports changed: local %d->%d node %d->%d", rule.LocalPort, localPort, rule.NodePort, nodePort)
	}
}
