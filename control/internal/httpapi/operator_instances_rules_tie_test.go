package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestGetOperatorInstancesRulesTieBreakOnID(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}
	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"op_rule_tie","email":"op-rule-tie@example.com","password":"secret-12"}`)))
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

	create := postInstance(t, srvURL, regOut.Token, []byte(`{"name":"rule-tie"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	instanceID := uuid.MustParse(created.ID)

	same := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	largerID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	smallerID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	insertTestInstanceRule(t, pool, ctx, instanceID, largerID, testLocalRulePort3, testNodePortC, same)
	insertTestInstanceRule(t, pool, ctx, instanceID, smallerID, testLocalRulePort4, testNodePortD, same)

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
	if out.Items[0].Rules[0].ID != smallerID.String() {
		t.Fatalf("first rule id: %s", out.Items[0].Rules[0].ID)
	}
}
