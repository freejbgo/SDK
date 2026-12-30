package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestGetOperatorInstancesRulesOrderByCreatedAt(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}
	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"op_rule_order","email":"op-rule-order@example.com","password":"secret-12"}`)))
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

	create := postInstance(t, srvURL, regOut.Token, []byte(`{"name":"rule-order"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	instanceID := uuid.MustParse(created.ID)

	firstID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	secondID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	t1 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Second)
	insertTestInstanceRule(t, pool, ctx, instanceID, firstID, testLocalRulePort1, testNodePortA, t1)
	insertTestInstanceRule(t, pool, ctx, instanceID, secondID, testLocalRulePort2, testNodePortB, t2)

	list := getOperatorInstances(t, srvURL, opToken)
	defer list.Body.Close()
	var out struct {
		Items []struct {
			Rules []struct {
				ID string `json:"id"`
			} `json:"rules"`
		} `json:"items"`
	}
	if err := json.NewDecoder(list.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 1 || len(out.Items[0].Rules) != 2 {
		t.Fatalf("items: %+v", out.Items)
	}
	if out.Items[0].Rules[0].ID != firstID.String() {
		t.Fatalf("first rule id: %s", out.Items[0].Rules[0].ID)
	}
}
