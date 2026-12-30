package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGetOperatorInstancesListsRulesAndDisabled(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"op_inst","email":"op-inst@example.com","password":"secret-12"}`)))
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

	active := postInstance(t, srvURL, regOut.Token, []byte(`{"name":"active-one"}`))
	defer active.Body.Close()
	var activeInst struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(active.Body).Decode(&activeInst); err != nil {
		t.Fatalf("decode: %v", err)
	}
	resp := postInstanceRule(t, srvURL, regOut.Token, activeInst.ID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	resp.Body.Close()

	disabled := postInstance(t, srvURL, regOut.Token, []byte(`{"name":"disabled-one"}`))
	defer disabled.Body.Close()
	var disabledInst struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(disabled.Body).Decode(&disabledInst); err != nil {
		t.Fatalf("decode disabled: %v", err)
	}
	resp2 := postInstanceRule(t, srvURL, regOut.Token, disabledInst.ID, []byte(fmt.Sprintf(`{"name":"off","localPort":%d,"originHost":"203.0.113.11","originPort":7000}`, testLocalRulePort1)))
	resp2.Body.Close()
	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled', expire_at = $2::timestamptz WHERE id = $1", disabledInst.ID, future); err != nil {
		t.Fatalf("disable: %v", err)
	}

	list := getOperatorInstances(t, srvURL, opToken)
	defer list.Body.Close()
	raw, err := io.ReadAll(list.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if list.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", list.StatusCode, raw)
	}
	if strings.Contains(string(raw), "nextCursor") {
		t.Fatalf("unexpected nextCursor: %s", raw)
	}

	var out struct {
		Items []struct {
			CustomerLoginName string `json:"customerLoginName"`
			Status            string `json:"status"`
			Rules             []struct {
				OriginHost string `json:"originHost"`
			} `json:"rules"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 2 {
		t.Fatalf("items: %d", len(out.Items))
	}
	var sawActive, sawDisabled bool
	for _, item := range out.Items {
		if item.CustomerLoginName != "op_inst" {
			t.Fatalf("customerLoginName: %q", item.CustomerLoginName)
		}
		if item.Status == "active" {
			sawActive = true
		}
		if item.Status == "disabled" {
			sawDisabled = true
		}
		if len(item.Rules) != 1 || item.Rules[0].OriginHost == "" {
			t.Fatalf("rules: %+v", item.Rules)
		}
	}
	if !sawActive || !sawDisabled {
		t.Fatalf("statuses: active=%v disabled=%v", sawActive, sawDisabled)
	}
}
