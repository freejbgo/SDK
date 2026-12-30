package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestGetOperatorInstancesOriginHostIPv6Text(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}
	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"op_ipv6","email":"op-ipv6@example.com","password":"secret-12"}`)))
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

	create := postInstance(t, srvURL, regOut.Token, []byte(`{"name":"ipv6-origin"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	instanceID := uuid.MustParse(created.ID)

	_, err = pool.Exec(ctx, `
		INSERT INTO forward_rules (instance_id, name, local_port, node_port, origin_host, origin_port)
		VALUES ($1, 'rule', testLocalRulePort0, testGlobalLimitNodePortBase, '2001:db8::1', 7000)
	`, instanceID)
	if err != nil {
		t.Fatalf("insert rule: %v", err)
	}

	list := getOperatorInstances(t, srvURL, opToken)
	defer list.Body.Close()
	var out struct {
		Items []struct {
			Rules []struct {
				OriginHost string `json:"originHost"`
			} `json:"rules"`
		} `json:"items"`
	}
	if err := json.NewDecoder(list.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 1 || len(out.Items[0].Rules) != 1 {
		t.Fatalf("items: %+v", out.Items)
	}
	if out.Items[0].Rules[0].OriginHost != "2001:db8::1" {
		t.Fatalf("originHost: %q", out.Items[0].Rules[0].OriginHost)
	}
}
