package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/instancekey"
)

func getInstanceKeys(t *testing.T, srvURL, token, instanceID string) *http.Response {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances/"+instanceID+"/keys", nil)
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

func TestListInstanceKeysOmitsPlaintextAndNullRevokedAt(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"list-keys"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	post := postInstanceKeys(t, srvURL, token, created.ID)
	defer post.Body.Close()
	var keyOut struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(post.Body).Decode(&keyOut); err != nil {
		t.Fatalf("decode post: %v", err)
	}

	list := getInstanceKeys(t, srvURL, token, created.ID)
	defer list.Body.Close()
	if list.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", list.StatusCode)
	}
	raw, err := io.ReadAll(list.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(raw), keyOut.Key) {
		t.Fatalf("list body contains key plaintext")
	}
	if strings.Contains(string(raw), `"key"`) {
		t.Fatalf("list body contains key field")
	}

	var out struct {
		Items []struct {
			ID        string          `json:"id"`
			Prefix    string          `json:"prefix"`
			CreatedAt string          `json:"createdAt"`
			RevokedAt json.RawMessage `json:"revokedAt"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if string(out.Items[0].RevokedAt) != "null" {
		t.Fatalf("revokedAt: %s", out.Items[0].RevokedAt)
	}
}

func insertTestInstanceKey(t *testing.T, pool *pgxpool.Pool, ctx context.Context, instanceID, keyID uuid.UUID, createdAt time.Time) {
	plain := "fixture-" + keyID.String()
	hash := instancekey.HashPlaintext(plain)
	prefix := instancekey.KeyPrefix("sk_" + strings.Repeat("a", 64))
	_, err := pool.Exec(ctx, `
		INSERT INTO instance_keys (id, instance_id, key_hash, prefix, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, keyID, instanceID, hash, prefix, createdAt)
	if err != nil {
		t.Fatalf("insert key: %v", err)
	}
}

func TestListInstanceKeysOrdersByCreatedAtDespiteSmallerLaterID(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"key-order"}`))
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
	insertTestInstanceKey(t, pool, ctx, instanceID, firstID, t1)
	insertTestInstanceKey(t, pool, ctx, instanceID, secondID, t2)

	list := getInstanceKeys(t, srvURL, token, created.ID)
	defer list.Body.Close()
	var out struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.NewDecoder(list.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 2 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.Items[0].ID != firstID.String() {
		t.Fatalf("first id: %s", out.Items[0].ID)
	}
}

func TestListInstanceKeysTieBreaksOnIDAtSameCreatedAt(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"key-tie"}`))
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
	insertTestInstanceKey(t, pool, ctx, instanceID, largerID, same)
	insertTestInstanceKey(t, pool, ctx, instanceID, smallerID, same)

	list := getInstanceKeys(t, srvURL, token, created.ID)
	defer list.Body.Close()
	var out struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.NewDecoder(list.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 2 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.Items[0].ID != smallerID.String() {
		t.Fatalf("first id: %s", out.Items[0].ID)
	}
}

func TestListInstanceKeysRevokedKeyKeepsCreatedAtOrder(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"key-revoked-order"}`))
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
	t1 := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Second)
	insertTestInstanceKey(t, pool, ctx, instanceID, firstID, t1)
	insertTestInstanceKey(t, pool, ctx, instanceID, secondID, t2)
	revokedAt := time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, "UPDATE instance_keys SET revoked_at = $2 WHERE id = $1", firstID, revokedAt); err != nil {
		t.Fatalf("revoke: %v", err)
	}

	list := getInstanceKeys(t, srvURL, token, created.ID)
	defer list.Body.Close()
	var out struct {
		Items []struct {
			ID        string          `json:"id"`
			RevokedAt json.RawMessage `json:"revokedAt"`
		} `json:"items"`
	}
	if err := json.NewDecoder(list.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 2 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.Items[0].ID != firstID.String() {
		t.Fatalf("first id: %s", out.Items[0].ID)
	}
	if string(out.Items[0].RevokedAt) == "null" {
		t.Fatalf("revokedAt missing on first item")
	}
}

func TestListInstanceKeysReturnsAllWithoutNextCursor(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET page_size = 10 WHERE id = 1"); err != nil {
		t.Fatalf("page_size: %v", err)
	}

	create := postInstance(t, srvURL, token, []byte(`{"name":"many-keys"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	for i := 0; i < 21; i++ {
		resp := postInstanceKeys(t, srvURL, token, created.ID)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %d: %d", i, resp.StatusCode)
		}
	}

	list := getInstanceKeys(t, srvURL, token, created.ID)
	defer list.Body.Close()
	raw, err := io.ReadAll(list.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(raw), "nextCursor") {
		t.Fatalf("unexpected nextCursor in body: %s", raw)
	}
	var out struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 21 {
		t.Fatalf("items: %d", len(out.Items))
	}
}

func TestListInstanceKeysOtherCustomerNotFound(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"foreign-keys"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	post := postInstanceKeys(t, srvURL, token, created.ID)
	defer post.Body.Close()
	var keyOut struct {
		Prefix string `json:"prefix"`
	}
	if err := json.NewDecoder(post.Body).Decode(&keyOut); err != nil {
		t.Fatalf("decode post: %v", err)
	}

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"keys_list_other","email":"keys-list-other@example.com","password":"secret-12"}`)))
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

	resp := getInstanceKeys(t, srvURL, regOut.Token, created.ID)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	if strings.Contains(string(raw), keyOut.Prefix) {
		t.Fatalf("body contains prefix: %s", raw)
	}
}
