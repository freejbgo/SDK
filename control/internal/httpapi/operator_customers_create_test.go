package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func postOperatorCustomer(t *testing.T, srvURL, opToken string, body []byte) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/customers", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return resp, raw
}

func TestPostOperatorCustomersCreatesCustomerWhenRegistrationClosed(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = false WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	body := []byte(`{"loginName":"ops_created","email":"ops-created@example.com","password":"secret-12"}`)
	resp, raw := postOperatorCustomer(t, srvURL, opToken, body)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Email != "ops-created@example.com" {
		t.Fatalf("email: %q", out.Email)
	}

	loginResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/login", "application/json",
		bytes.NewReader([]byte(`{"loginName":"ops_created","password":"secret-12"}`)))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		loginRaw, _ := io.ReadAll(loginResp.Body)
		t.Fatalf("login status: %d body=%s", loginResp.StatusCode, loginRaw)
	}
}

func TestPostOperatorCustomersEmailTaken(t *testing.T) {
	_, srvURL, opToken := setupOperatorHTTPServer(t)
	_ = registerCustomer(t, srvURL, "taken@example.com")

	resp, _ := postOperatorCustomer(t, srvURL, opToken, []byte(`{"loginName":"taken","email":"taken@example.com","password":"secret-12"}`))
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}

func TestPostOperatorCustomersCustomerForbidden(t *testing.T) {
	_, srvURL, _ := setupOperatorHTTPServer(t)
	custToken := registerCustomer(t, srvURL, "forbid-create@example.com")

	resp, _ := postOperatorCustomer(t, srvURL, custToken, []byte(`{"loginName":"new","email":"new@example.com","password":"secret-12"}`))
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}