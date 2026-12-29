package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/httpapi"
	"shield/control/internal/migrate"
	"shield/control/internal/passwordreset"
)

func TestResetPasswordWithToken(t *testing.T) {
	url := testDatabaseURL(t)
	ctx := context.Background()
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	email := "forgot-flow@example.com"
	regBody := []byte(`{"email":"` + email + `","password":"secret-12"}`)
	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}
	regResp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/register", "application/json", bytes.NewReader(regBody))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	regResp.Body.Close()
	if regResp.StatusCode != http.StatusOK {
		t.Fatalf("register status: %d", regResp.StatusCode)
	}

	var userID string
	if err := pool.QueryRow(ctx, "SELECT id::text FROM users WHERE email = $1", email).Scan(&userID); err != nil {
		t.Fatalf("user: %v", err)
	}
	token, err := passwordreset.Create(ctx, rdb, userID)
	if err != nil {
		t.Fatalf("token: %v", err)
	}

	body, _ := json.Marshal(map[string]string{
		"token":       token,
		"newPassword": "reset-pass-99",
	})
	resp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/reset-password", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("reset: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("reset status: %d", resp.StatusCode)
	}

	var hash string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", email).Scan(&hash); err != nil {
		t.Fatalf("hash: %v", err)
	}
	match, err := argon2id.ComparePasswordAndHash("reset-pass-99", hash)
	if err != nil || !match {
		t.Fatalf("password not updated")
	}
}