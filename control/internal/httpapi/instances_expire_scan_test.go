package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/bootstrap"
	"shield/control/internal/httpapi"
	"shield/control/internal/instanceexpire"
	"shield/control/internal/migrate"
)

func setupCustomerPoolBeforeServe(t *testing.T) (*pgxpool.Pool, context.Context, uuid.UUID) {
	t.Setenv("CA_DIR", t.TempDir())
	url := testDatabaseURL(t)
	ctx := context.Background()
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}
	t.Setenv("OPERATOR_EMAIL", "op@example.com")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", "op-secret-91")
	if err := bootstrap.EnsureOperator(ctx, pool); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	t.Cleanup(srv.Close)

	regResp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"cust","email":"cust@example.com","password":"secret-12"}`)))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer regResp.Body.Close()
	var regOut struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(regResp.Body).Decode(&regOut); err != nil {
		t.Fatalf("decode: %v", err)
	}

	return pool, ctx, customerUserID(t, pool, ctx)
}

func TestExpiryScanOnStartupMarksPastActiveInstances(t *testing.T) {
	pool, ctx, custID := setupCustomerPoolBeforeServe(t)

	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	pastID := uuid.New()
	futureID := uuid.New()
	insertTestInstance(t, pool, ctx, custID, pastID, "past", past)
	insertTestInstance(t, pool, ctx, custID, futureID, "future", future)

	instanceexpire.Start(ctx, pool)

	var pastStatus string
	var pastExpire time.Time
	if err := pool.QueryRow(ctx, "SELECT status, expire_at FROM instances WHERE id = $1", pastID).Scan(&pastStatus, &pastExpire); err != nil {
		t.Fatalf("past row: %v", err)
	}
	if pastStatus != "expired" {
		t.Fatalf("past status: %q", pastStatus)
	}
	if !pastExpire.UTC().Equal(past) {
		t.Fatalf("past expire_at: %v", pastExpire)
	}

	var futureStatus string
	var futureExpire time.Time
	if err := pool.QueryRow(ctx, "SELECT status, expire_at FROM instances WHERE id = $1", futureID).Scan(&futureStatus, &futureExpire); err != nil {
		t.Fatalf("future row: %v", err)
	}
	if futureStatus != "active" {
		t.Fatalf("future status: %q", futureStatus)
	}
	if !futureExpire.UTC().Equal(future) {
		t.Fatalf("future expire_at: %v", futureExpire)
	}
}

func TestExpiryScanDoesNotExpireDisabledInstances(t *testing.T) {
	pool, ctx, custID := setupCustomerPoolBeforeServe(t)

	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	disabledID := uuid.New()
	activePastID := uuid.New()
	insertTestInstance(t, pool, ctx, custID, disabledID, "disabled-past", past)
	insertTestInstance(t, pool, ctx, custID, activePastID, "active-past", past)
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled' WHERE id = $1", disabledID); err != nil {
		t.Fatalf("disable: %v", err)
	}

	instanceexpire.Start(ctx, pool)

	var disabledStatus string
	var disabledExpire time.Time
	if err := pool.QueryRow(ctx, "SELECT status, expire_at FROM instances WHERE id = $1", disabledID).Scan(&disabledStatus, &disabledExpire); err != nil {
		t.Fatalf("disabled row: %v", err)
	}
	if disabledStatus != "disabled" {
		t.Fatalf("disabled status: %q", disabledStatus)
	}
	if !disabledExpire.UTC().Equal(past) {
		t.Fatalf("disabled expire_at: %v", disabledExpire)
	}

	var activeStatus string
	var activeExpire time.Time
	if err := pool.QueryRow(ctx, "SELECT status, expire_at FROM instances WHERE id = $1", activePastID).Scan(&activeStatus, &activeExpire); err != nil {
		t.Fatalf("active row: %v", err)
	}
	if activeStatus != "expired" {
		t.Fatalf("active status: %q", activeStatus)
	}
	if !activeExpire.UTC().Equal(past) {
		t.Fatalf("active expire_at: %v", activeExpire)
	}
}
