package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestPutInstanceRuleChangeNameOnly(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-name"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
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

	putBody := []byte(`{"name":"renamed","originHost":"203.0.113.10","originPort":7000}`)
	put := putInstanceRule(t, srvURL, token, created.ID, rule.ID, putBody)
	defer put.Body.Close()
	if put.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(put.Body)
		t.Fatalf("status: %d body=%s", put.StatusCode, raw)
	}
	var out struct {
		Name      string `json:"name"`
		LocalPort int    `json:"localPort"`
		NodePort  int    `json:"nodePort"`
	}
	if err := json.NewDecoder(put.Body).Decode(&out); err != nil {
		t.Fatalf("decode put: %v", err)
	}
	if out.Name != "renamed" || out.LocalPort != rule.LocalPort || out.NodePort != rule.NodePort {
		t.Fatalf("response: %+v", out)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore+1 {
		t.Fatalf("config_epoch: before=%d after=%d", epochBefore, epochAfter)
	}

	var storedName string
	var localPort, nodePort int
	if err := pool.QueryRow(ctx, "SELECT name, local_port, node_port FROM forward_rules WHERE id = $1", rule.ID).Scan(&storedName, &localPort, &nodePort); err != nil {
		t.Fatalf("row: %v", err)
	}
	if storedName != "renamed" || localPort != rule.LocalPort || nodePort != rule.NodePort {
		t.Fatalf("stored: name=%q local=%d node=%d", storedName, localPort, nodePort)
	}
}

func TestPutInstanceRuleChangeOriginOnly(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-origin"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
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

	putBody := []byte(`{"name":"game","originHost":"203.0.113.11","originPort":8000}`)
	put := putInstanceRule(t, srvURL, token, created.ID, rule.ID, putBody)
	defer put.Body.Close()
	if put.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(put.Body)
		t.Fatalf("status: %d body=%s", put.StatusCode, raw)
	}
	var out struct {
		OriginHost string `json:"originHost"`
		OriginPort int    `json:"originPort"`
		LocalPort  int    `json:"localPort"`
		NodePort   int    `json:"nodePort"`
	}
	if err := json.NewDecoder(put.Body).Decode(&out); err != nil {
		t.Fatalf("decode put: %v", err)
	}
	if out.OriginHost != "203.0.113.11" || out.OriginPort != 8000 || out.LocalPort != rule.LocalPort || out.NodePort != rule.NodePort {
		t.Fatalf("response: %+v", out)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore+1 {
		t.Fatalf("config_epoch: before=%d after=%d", epochBefore, epochAfter)
	}

	var storedHost string
	var originPort, localPort, nodePort int
	if err := pool.QueryRow(ctx, "SELECT origin_host, origin_port, local_port, node_port FROM forward_rules WHERE id = $1", rule.ID).Scan(&storedHost, &originPort, &localPort, &nodePort); err != nil {
		t.Fatalf("row: %v", err)
	}
	if storedHost != "203.0.113.11" || originPort != 8000 || localPort != rule.LocalPort || nodePort != rule.NodePort {
		t.Fatalf("stored: host=%q originPort=%d local=%d node=%d", storedHost, originPort, localPort, nodePort)
	}
}
