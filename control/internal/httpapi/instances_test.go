package httpapi_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/bootstrap"
	"shield/control/internal/ca"
	"shield/control/internal/httpapi"
	"shield/control/internal/migrate"
)

func setupCustomerHTTPServer(t *testing.T) (*pgxpool.Pool, string, string, string) {
	caDir := t.TempDir()
	t.Setenv("CA_DIR", caDir)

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
	return pool, srv.URL, regOut.Token, caDir
}

func postInstance(t *testing.T, srvURL, token string, body []byte) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/instances", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	return resp
}

func instanceCount(t *testing.T, pool *pgxpool.Pool, ctx context.Context) int {
	var n int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instances").Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func TestPostInstanceRejects65CodePointName(t *testing.T) {
	pool, srvURL, token, caDir := setupCustomerHTTPServer(t)
	ctx := context.Background()

	name := strings.Repeat("测", 65)
	body, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp := postInstance(t, srvURL, token, body)
	assertInvalidBody(t, resp)

	if instanceCount(t, pool, ctx) != 0 {
		t.Fatal("instance row created")
	}
	entries, err := os.ReadDir(filepath.Join(caDir, "instances"))
	if err != nil {
		if !os.IsNotExist(err) {
			t.Fatalf("instances dir: %v", err)
		}
	} else if len(entries) != 0 {
		t.Fatalf("unexpected CA files: %d", len(entries))
	}
}

func TestPostInstanceAllowsSameNameForOtherCustomer(t *testing.T) {
	pool, srvURL, token, caDir := setupCustomerHTTPServer(t)
	ctx := context.Background()

	first := postInstance(t, srvURL, token, []byte(`{"name":"Ab"}`))
	first.Body.Close()
	if first.StatusCode != http.StatusOK {
		t.Fatalf("first status: %d", first.StatusCode)
	}

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"other","email":"other@example.com","password":"secret-12"}`)))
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

	second := postInstance(t, srvURL, regOut.Token, []byte(`{"name":"Ab"}`))
	defer second.Body.Close()
	if second.StatusCode != http.StatusOK {
		t.Fatalf("second status: %d", second.StatusCode)
	}
	var out struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(second.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Name != "Ab" {
		t.Fatalf("name: %q", out.Name)
	}
	if instanceCount(t, pool, ctx) != 2 {
		t.Fatalf("instance count: %d", instanceCount(t, pool, ctx))
	}
	entries, err := os.ReadDir(filepath.Join(caDir, "instances"))
	if err != nil {
		t.Fatalf("instances dir: %v", err)
	}
	if len(entries) != 4 {
		t.Fatalf("expected 4 CA files, got %d", len(entries))
	}
}

func TestPostInstanceRejectsTrimmedDuplicateName(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	first := postInstance(t, srvURL, token, []byte(`{"name":"Ab"}`))
	first.Body.Close()
	if first.StatusCode != http.StatusOK {
		t.Fatalf("first status: %d", first.StatusCode)
	}

	second := postInstance(t, srvURL, token, []byte(`{"name":"  Ab  "}`))
	defer second.Body.Close()
	if second.StatusCode != http.StatusConflict {
		t.Fatalf("status: %d", second.StatusCode)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(second.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "name_taken" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if instanceCount(t, pool, ctx) != 1 {
		t.Fatalf("instance count: %d", instanceCount(t, pool, ctx))
	}
}

func TestPostInstanceRejectsDuplicateName(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	first := postInstance(t, srvURL, token, []byte(`{"name":"game"}`))
	first.Body.Close()
	if first.StatusCode != http.StatusOK {
		t.Fatalf("first status: %d", first.StatusCode)
	}

	second := postInstance(t, srvURL, token, []byte(`{"name":"game"}`))
	defer second.Body.Close()
	if second.StatusCode != http.StatusConflict {
		t.Fatalf("status: %d", second.StatusCode)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(second.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "name_taken" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if instanceCount(t, pool, ctx) != 1 {
		t.Fatalf("instance count: %d", instanceCount(t, pool, ctx))
	}
}

func TestPostInstanceAllowsDistinctCaseNames(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	for _, name := range []string{"A", "a"} {
		body, err := json.Marshal(map[string]string{"name": name})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		resp := postInstance(t, srvURL, token, body)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status for %q: %d", name, resp.StatusCode)
		}
		var out struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if out.Name != name {
			t.Fatalf("name: got %q want %q", out.Name, name)
		}
	}
	if instanceCount(t, pool, ctx) != 2 {
		t.Fatalf("instance count: %d", instanceCount(t, pool, ctx))
	}
}

func TestPostInstanceRejectsBlankName(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	resp := postInstance(t, srvURL, token, []byte(`{"name":"   "}`))
	assertInvalidBody(t, resp)

	if instanceCount(t, pool, ctx) != 0 {
		t.Fatal("instance row created")
	}
}

func TestPostInstanceTrimsNameWhitespace(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	resp := postInstance(t, srvURL, token, []byte(`{"name":"  Ab  "}`))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Name != "Ab" {
		t.Fatalf("name: %q", out.Name)
	}
	var stored string
	if err := pool.QueryRow(ctx, "SELECT name FROM instances LIMIT 1").Scan(&stored); err != nil {
		t.Fatalf("db: %v", err)
	}
	if stored != "Ab" {
		t.Fatalf("stored name: %q", stored)
	}
}

func TestPostInstanceAccepts64CodePointName(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	name := strings.Repeat("测", 64)
	body, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp := postInstance(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Name != name {
		t.Fatalf("name: %q", out.Name)
	}
	var stored string
	if err := pool.QueryRow(ctx, "SELECT name FROM instances LIMIT 1").Scan(&stored); err != nil {
		t.Fatalf("db: %v", err)
	}
	if stored != name {
		t.Fatalf("stored name: %q", stored)
	}
}

func TestPostInstanceWritesClientCABeforeInsert(t *testing.T) {
	_, srvURL, token, caDir := setupCustomerHTTPServer(t)

	var hookID uuid.UUID
	httpapi.SetBeforeInstanceInsert(func(instanceID uuid.UUID, caBase string) {
		hookID = instanceID
		if caBase != caDir {
			t.Fatalf("ca base: %q", caBase)
		}
		if !ca.InstanceCAExists(caBase, instanceID) {
			t.Fatal("client CA files missing before insert")
		}
	})
	t.Cleanup(func() { httpapi.SetBeforeInstanceInsert(nil) })

	resp := postInstance(t, srvURL, token, []byte(`{"name":"game-1"}`))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if hookID == uuid.Nil {
		t.Fatal("insert hook not called")
	}
	if strings.ToLower(hookID.String()) != out.ID {
		t.Fatalf("id mismatch: hook %s body %s", hookID, out.ID)
	}
	if !ca.InstanceCAExists(caDir, hookID) {
		t.Fatal("client CA files missing after success")
	}
	keyPath := ca.InstanceKeyPath(caDir, out.ID)
	certPath := ca.InstanceCertPath(caDir, out.ID)
	if _, err := os.Stat(keyPath); err != nil {
		t.Fatalf("key: %v", err)
	}
	if _, err := os.Stat(certPath); err != nil {
		t.Fatalf("cert: %v", err)
	}
	if filepath.Base(keyPath) != out.ID+".key" {
		t.Fatalf("key name: %s", keyPath)
	}
}

func TestPostInstanceUsesUpdatedTrialQuotasForNewOnly(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	first := postInstance(t, srvURL, token, []byte(`{"name":"first"}`))
	defer first.Body.Close()
	if first.StatusCode != http.StatusOK {
		t.Fatalf("first status: %d", first.StatusCode)
	}
	var firstOut struct {
		DeviceLimit      int `json:"deviceLimit"`
		ConcurrencyLimit int `json:"concurrencyLimit"`
		BandwidthMbps    int `json:"bandwidthMbps"`
		ExpireAt         string `json:"expireAt"`
	}
	if err := json.NewDecoder(first.Body).Decode(&firstOut); err != nil {
		t.Fatalf("decode first: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		UPDATE system_settings SET
			trial_days = 14,
			trial_device_limit = 20,
			trial_concurrency = 200,
			trial_bandwidth_mbps = 20
		WHERE id = 1
	`); err != nil {
		t.Fatalf("settings: %v", err)
	}

	second := postInstance(t, srvURL, token, []byte(`{"name":"second"}`))
	defer second.Body.Close()
	if second.StatusCode != http.StatusOK {
		t.Fatalf("second status: %d", second.StatusCode)
	}
	var secondOut struct {
		DeviceLimit      int `json:"deviceLimit"`
		ConcurrencyLimit int `json:"concurrencyLimit"`
		BandwidthMbps    int `json:"bandwidthMbps"`
	}
	if err := json.NewDecoder(second.Body).Decode(&secondOut); err != nil {
		t.Fatalf("decode second: %v", err)
	}
	if secondOut.DeviceLimit != 20 || secondOut.ConcurrencyLimit != 200 || secondOut.BandwidthMbps != 20 {
		t.Fatalf("second quotas: %+v", secondOut)
	}

	var (
		deviceLimit      int
		concurrencyLimit int
		bandwidthMbps    int
		expireAt         time.Time
	)
	if err := pool.QueryRow(ctx, `
		SELECT device_limit, concurrency_limit, bandwidth_mbps, expire_at
		FROM instances WHERE name = 'first'
	`).Scan(&deviceLimit, &concurrencyLimit, &bandwidthMbps, &expireAt); err != nil {
		t.Fatalf("first row: %v", err)
	}
	if deviceLimit != firstOut.DeviceLimit ||
		concurrencyLimit != firstOut.ConcurrencyLimit ||
		bandwidthMbps != firstOut.BandwidthMbps {
		t.Fatalf("first quotas changed in DB")
	}
	firstExpire, err := time.Parse(time.RFC3339Nano, firstOut.ExpireAt)
	if err != nil {
		t.Fatalf("parse expireAt: %v", err)
	}
	if !expireAt.UTC().Equal(firstExpire.UTC()) {
		t.Fatalf("first expire_at changed: db %v json %v", expireAt, firstExpire)
	}
}

func TestGetInstancesReturnsAllIgnoringLimit(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	for _, name := range []string{"one", "two"} {
		resp := postInstance(t, srvURL, token, []byte(`{"name":"`+name+`"}`))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %s: %d", name, resp.StatusCode)
		}
	}

	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	listResp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer listResp.Body.Close()
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", listResp.StatusCode)
	}
	var listOut struct {
		Items      []map[string]interface{} `json:"items"`
		NextCursor string                   `json:"nextCursor"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&listOut); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(listOut.Items) != 2 {
		t.Fatalf("items: %d", len(listOut.Items))
	}
	if listOut.NextCursor != "" {
		t.Fatalf("nextCursor: %q", listOut.NextCursor)
	}

	// First create response id for single GET
	create := postInstance(t, srvURL, token, []byte(`{"name":"three"}`))
	defer create.Body.Close()
	var created struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode create: %v", err)
	}

	getReq, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances/"+created.ID, nil)
	if err != nil {
		t.Fatalf("get req: %v", err)
	}
	getReq.Header.Set("Authorization", "Bearer "+token)
	getResp, err := controlTestHTTPClient.Do(getReq)
	if err != nil {
		t.Fatalf("get one: %v", err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("get status: %d", getResp.StatusCode)
	}
	var single struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Items []interface{} `json:"items"`
	}
	if err := json.NewDecoder(getResp.Body).Decode(&single); err != nil {
		t.Fatalf("decode single: %v", err)
	}
	if single.Items != nil {
		t.Fatal("single instance should not be wrapped in items")
	}
	if single.ID != created.ID || single.Name != "three" {
		t.Fatalf("single: %+v", single)
	}
}

func restoreSystemSettings(t *testing.T, pool *pgxpool.Pool, ctx context.Context) {
	_, err := pool.Exec(ctx, `
		INSERT INTO system_settings (
			id, product_name, browser_title, customer_console_title, operator_console_title
		) VALUES (1, 'SDK', 'SDK', '客户后台', '运营后台')
		ON CONFLICT (id) DO UPDATE SET
			product_name = EXCLUDED.product_name,
			browser_title = EXCLUDED.browser_title,
			customer_console_title = EXCLUDED.customer_console_title,
			operator_console_title = EXCLUDED.operator_console_title
	`)
	if err != nil {
		t.Fatalf("restore settings: %v", err)
	}
}

func TestPostInstanceRemovesCAOnInsertFailure(t *testing.T) {
	pool, srvURL, token, caDir := setupCustomerHTTPServer(t)
	ctx := context.Background()

	httpapi.SetBeforeInstanceInsert(func(instanceID uuid.UUID, caBase string) {
		if _, err := pool.Exec(ctx, "DELETE FROM system_settings WHERE id = 1"); err != nil {
			t.Fatalf("delete settings: %v", err)
		}
	})
	t.Cleanup(func() {
		httpapi.SetBeforeInstanceInsert(nil)
		restoreSystemSettings(t, pool, ctx)
	})

	resp := postInstance(t, srvURL, token, []byte(`{"name":"rollback"}`))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	if instanceCount(t, pool, ctx) != 0 {
		t.Fatal("instance row created")
	}
	entries, err := os.ReadDir(filepath.Join(caDir, "instances"))
	if err != nil {
		if !os.IsNotExist(err) {
			t.Fatalf("instances dir: %v", err)
		}
	} else if len(entries) != 0 {
		t.Fatalf("CA files left behind: %d", len(entries))
	}
}

func loadInstanceClientCert(t *testing.T, caDir, instanceID string) *x509.Certificate {
	certPath := ca.InstanceCertPath(caDir, instanceID)
	pemBytes, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatalf("read cert: %v", err)
	}
	block, _ := pem.Decode(pemBytes)
	if block == nil || block.Type != "CERTIFICATE" {
		t.Fatal("invalid PEM certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}
	return cert
}

func TestPostInstanceClientCAFilePermissions(t *testing.T) {
	_, srvURL, token, caDir := setupCustomerHTTPServer(t)

	resp := postInstance(t, srvURL, token, []byte(`{"name":"perm-check"}`))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	keyInfo, err := os.Stat(ca.InstanceKeyPath(caDir, out.ID))
	if err != nil {
		t.Fatalf("key stat: %v", err)
	}
	if keyInfo.Mode().Perm() != 0o600 {
		t.Fatalf("key perm: %o", keyInfo.Mode().Perm())
	}
	certInfo, err := os.Stat(ca.InstanceCertPath(caDir, out.ID))
	if err != nil {
		t.Fatalf("cert stat: %v", err)
	}
	if certInfo.Mode().Perm() != 0o644 {
		t.Fatalf("cert perm: %o", certInfo.Mode().Perm())
	}
}

func TestPostInstanceClientCAContent(t *testing.T) {
	_, srvURL, token, caDir := setupCustomerHTTPServer(t)

	resp := postInstance(t, srvURL, token, []byte(`{"name":"ca-check"}`))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	cert := loadInstanceClientCert(t, caDir, out.ID)
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Fatalf("public key type: %T", cert.PublicKey)
	}
	if pub.Curve != elliptic.P256() {
		t.Fatal("expected ECDSA P-256")
	}
	if !cert.BasicConstraintsValid || !cert.IsCA {
		t.Fatal("expected Basic Constraints CA:TRUE")
	}
	if cert.KeyUsage&x509.KeyUsageCertSign == 0 || cert.KeyUsage&x509.KeyUsageCRLSign == 0 {
		t.Fatalf("key usage: %v", cert.KeyUsage)
	}
}
