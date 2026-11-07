package httpapi_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func customerUserID(t *testing.T, pool *pgxpool.Pool, ctx context.Context) uuid.UUID {
	var id uuid.UUID
	if err := pool.QueryRow(ctx, "SELECT id FROM users WHERE email = 'cust@example.com'").Scan(&id); err != nil {
		t.Fatalf("user id: %v", err)
	}
	return id
}

func insertTestInstance(t *testing.T, pool *pgxpool.Pool, ctx context.Context, customerID uuid.UUID, id uuid.UUID, name string, createdAt time.Time) {
	_, err := pool.Exec(ctx, `
		INSERT INTO instances (
			id, customer_id, name, status, expire_at,
			device_limit, concurrency_limit, bandwidth_mbps, created_at
		)
		SELECT $1, $2, $3, 'active',
			now() + (trial_days || ' days')::interval,
			trial_device_limit, trial_concurrency, trial_bandwidth_mbps, $4
		FROM system_settings WHERE id = 1
	`, id, customerID, name, createdAt)
	if err != nil {
		t.Fatalf("insert instance: %v", err)
	}
}

func listInstances(t *testing.T, srvURL, token, query string) *http.Response {
	url := srvURL + "/v1/instances"
	if query != "" {
		url += "?" + query
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	return resp
}

func TestListInstancesDefaultPageSize(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET page_size = 15 WHERE id = 1"); err != nil {
		t.Fatalf("page_size: %v", err)
	}
	for i := 0; i < 16; i++ {
		resp := postInstance(t, srvURL, token, []byte(fmt.Sprintf(`{"name":"inst-%02d"}`, i)))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %d: %d", i, resp.StatusCode)
		}
	}

	resp := listInstances(t, srvURL, token, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Items      []struct{} `json:"items"`
		NextCursor string     `json:"nextCursor"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 15 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.NextCursor == "" {
		t.Fatal("nextCursor empty")
	}
}

func TestListInstancesCursorSkipsToNextIDAtSameCreatedAt(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	custID := customerUserID(t, pool, ctx)

	same := time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)
	firstID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	secondID := uuid.MustParse("22222222-2222-4222-8222-222222222222")

	insertTestInstance(t, pool, ctx, custID, firstID, "a", same)
	insertTestInstance(t, pool, ctx, custID, secondID, "b", same)

	cursorRaw := "2026-10-18T00:00:00Z/11111111-1111-4111-8111-111111111111"
	cursor := base64.RawURLEncoding.EncodeToString([]byte(cursorRaw))

	resp := listInstances(t, srvURL, token, "limit=1&cursor="+cursor)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.Items[0].ID != secondID.String() {
		t.Fatalf("id: %s", out.Items[0].ID)
	}
}

func TestListInstancesLimitCursorPagesByCreatedAt(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	custID := customerUserID(t, pool, ctx)

	t1 := time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)
	t2 := t1.Add(1)
	firstID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	secondID := uuid.MustParse("22222222-2222-4222-8222-222222222222")

	insertTestInstance(t, pool, ctx, custID, firstID, "earlier", t1)
	insertTestInstance(t, pool, ctx, custID, secondID, "later", t2)

	page1 := listInstances(t, srvURL, token, "limit=1")
	defer page1.Body.Close()
	var out1 struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}
	if err := json.NewDecoder(page1.Body).Decode(&out1); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out1.Items) != 1 || out1.Items[0].ID != firstID.String() {
		t.Fatalf("page1: %+v", out1.Items)
	}
	if out1.NextCursor == "" {
		t.Fatal("nextCursor empty")
	}

	page2 := listInstances(t, srvURL, token, "limit=1&cursor="+out1.NextCursor)
	defer page2.Body.Close()
	var out2 struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.NewDecoder(page2.Body).Decode(&out2); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out2.Items) != 1 || out2.Items[0].ID != secondID.String() {
		t.Fatalf("page2: %+v", out2.Items)
	}
}

func TestListInstancesOrdersByIDWhenCreatedAtEqual(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	custID := customerUserID(t, pool, ctx)

	same := time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)
	smallerID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	largerID := uuid.MustParse("22222222-2222-4222-8222-222222222222")

	insertTestInstance(t, pool, ctx, custID, largerID, "b", same)
	insertTestInstance(t, pool, ctx, custID, smallerID, "a", same)

	resp := listInstances(t, srvURL, token, "")
	defer resp.Body.Close()
	var out struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 2 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.Items[0].ID != smallerID.String() {
		t.Fatalf("first id: %s", out.Items[0].ID)
	}
}

func TestListInstancesOrdersEarlierCreatedAtFirstDespiteSmallerLaterID(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	custID := customerUserID(t, pool, ctx)

	firstID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	secondID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	t1 := time.Date(2026, 10, 17, 12, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Minute)

	insertTestInstance(t, pool, ctx, custID, firstID, "first", t1)
	insertTestInstance(t, pool, ctx, custID, secondID, "second", t2)

	resp := listInstances(t, srvURL, token, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 2 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.Items[0].ID != firstID.String() {
		t.Fatalf("first item id: %s", out.Items[0].ID)
	}
}
