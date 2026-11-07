package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func enableRegistration(t *testing.T, pool *pgxpool.Pool, ctx context.Context) {
	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}
}

func registerCustomer(t *testing.T, srvURL, email string) string {
	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(
		`{"email":"`+email+`","password":"secret-12"}`,
	)))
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
	return regOut.Token
}

func createCustomerInstanceID(t *testing.T, srvURL, token, name string) string {
	create := postInstance(t, srvURL, token, []byte(`{"name":"`+name+`"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode instance: %v", err)
	}
	return created.ID
}
