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

	"shield/control/internal/instancekey"
)

func postInstanceKeys(t *testing.T, srvURL, token, instanceID string) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/instances/"+instanceID+"/keys", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	return resp
}

func TestPostInstanceKeysReturnsPlaintextOnce(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"key-host"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceKeys(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var out struct {
		ID     string `json:"id"`
		Key    string `json:"key"`
		Prefix string `json:"prefix"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if out.ID == "" || out.Key == "" || out.Prefix == "" {
		t.Fatalf("missing fields: %+v", out)
	}
	if !strings.HasPrefix(out.Key, "sk_") {
		t.Fatalf("key prefix: %q", out.Key)
	}
	if len(out.Key) != 67 {
		t.Fatalf("key len: %d", len(out.Key))
	}
	if strings.Count(string(raw), out.Key) != 1 {
		t.Fatalf("key plaintext appears more than once in body")
	}
}

func TestPostInstanceKeysOtherCustomerNotFound(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"victim-keys"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	var before int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instance_keys").Scan(&before); err != nil {
		t.Fatalf("count: %v", err)
	}

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"keys_other","email":"keys-other@example.com","password":"secret-12"}`)))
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

	resp := postInstanceKeys(t, srvURL, regOut.Token, created.ID)
	assertAPINotFound(t, resp)

	var after int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instance_keys").Scan(&after); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if after != before {
		t.Fatalf("keys: before %d after %d", before, after)
	}
}

func TestPostInstanceKeysStoresHashNotPlaintext(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"hash-store"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceKeys(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	var out struct {
		ID  string `json:"id"`
		Key string `json:"key"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	wantHash := instancekey.HashPlaintext(out.Key)
	var storedHash, storedPrefix string
	if err := pool.QueryRow(ctx, "SELECT key_hash, prefix FROM instance_keys WHERE id = $1", out.ID).Scan(&storedHash, &storedPrefix); err != nil {
		t.Fatalf("row: %v", err)
	}
	if storedHash != wantHash {
		t.Fatalf("key_hash: %q want %q", storedHash, wantHash)
	}
	if len(storedHash) != 64 {
		t.Fatalf("hash len: %d", len(storedHash))
	}
	if storedHash == out.Key || storedPrefix == out.Key {
		t.Fatalf("plaintext stored in database columns")
	}
}

func TestPostInstanceKeysPrefixIsFirstElevenCharacters(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"prefix-host"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceKeys(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	var out struct {
		ID     string `json:"id"`
		Key    string `json:"key"`
		Prefix string `json:"prefix"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := out.Key[:11]
	if out.Prefix != want {
		t.Fatalf("response prefix: %q want %q", out.Prefix, want)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT prefix FROM instance_keys WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != want {
		t.Fatalf("stored prefix: %q want %q", stored, want)
	}
}

func TestPostInstanceKeysDisabledInstanceInactive(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"disabled-keys"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled', expire_at = $2::timestamptz WHERE id = $1", created.ID, future); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postInstanceKeys(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "instance_inactive" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if strings.Contains(string(raw), `"key"`) {
		t.Fatalf("body contains key: %s", raw)
	}
}

func TestPostInstanceKeysActivePastExpireAtSucceeds(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"stale-active-keys"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, "UPDATE instances SET expire_at = $2 WHERE id = $1", created.ID, past); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postInstanceKeys(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ID     string `json:"id"`
		Key    string `json:"key"`
		Prefix string `json:"prefix"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.ID == "" || out.Key == "" || out.Prefix == "" {
		t.Fatalf("missing fields: %+v", out)
	}

	var status string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", created.ID).Scan(&status); err != nil {
		t.Fatalf("status: %v", err)
	}
	if status != "active" {
		t.Fatalf("instance status: %q", status)
	}
}

func TestPostInstanceKeysExpiredInstanceInactive(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"expired-keys"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired', expire_at = $2::timestamptz WHERE id = $1", created.ID, future); err != nil {
		t.Fatalf("update: %v", err)
	}

	resp := postInstanceKeys(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "instance_inactive" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if strings.Contains(string(raw), `"key"`) {
		t.Fatalf("body contains key: %s", raw)
	}
}
