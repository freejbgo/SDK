package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/alexedwards/argon2id"
)

func TestOperatorResetCustomerPassword(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	enableRegistration(t, pool, context.Background())
	email := "o9-reset@example.com"
	_ = registerCustomer(t, srvURL, email)

	raw, status := getOperatorCustomers(t, srvURL, opToken, "")
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var customerID string
	for _, item := range list.Items {
		if item.Email == email {
			customerID = item.ID
			break
		}
	}
	if customerID == "" {
		t.Fatalf("customer not found")
	}

	body, _ := json.Marshal(map[string]string{"newPassword": "operator-set-99"})
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/customers/"+customerID+"/password", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("reset status: %d", resp.StatusCode)
	}

	var hash string
	if err := pool.QueryRow(context.Background(), "SELECT password_hash FROM users WHERE email = $1", email).Scan(&hash); err != nil {
		t.Fatalf("hash: %v", err)
	}
	match, err := argon2id.ComparePasswordAndHash("operator-set-99", hash)
	if err != nil || !match {
		t.Fatalf("password not updated")
	}

	loginBody := []byte(`{"loginName":"` + loginNameForTestEmail(email) + `","password":"operator-set-99"}`)
	loginResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login after reset: %d", loginResp.StatusCode)
	}
}