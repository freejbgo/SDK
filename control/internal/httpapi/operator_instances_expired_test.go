package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestGetOperatorInstancesIncludesExpiredInstance(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"expired_op","email":"expired-op@example.com","password":"secret-12"}`)))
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

	create := postInstance(t, srvURL, regOut.Token, []byte(`{"name":"only-one"}`))
	defer create.Body.Close()
	var inst struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&inst); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired' WHERE id = $1", inst.ID); err != nil {
		t.Fatalf("expire: %v", err)
	}

	var dbStatus string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances").Scan(&dbStatus); err != nil {
		t.Fatalf("db status: %v", err)
	}
	if dbStatus != "expired" {
		t.Fatalf("db status: %q", dbStatus)
	}

	list := getOperatorInstances(t, srvURL, opToken)
	defer list.Body.Close()
	var out struct {
		Items []struct {
			Status string `json:"status"`
		} `json:"items"`
	}
	if err := json.NewDecoder(list.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.Items[0].Status != "expired" {
		t.Fatalf("status: %q", out.Items[0].Status)
	}
}
