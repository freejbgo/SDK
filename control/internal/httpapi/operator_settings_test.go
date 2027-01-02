package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/bootstrap"
	"shield/control/internal/httpapi"
	"shield/control/internal/migrate"
)

func operatorSettingsBody(timezone string, overrides map[string]interface{}) []byte {
	body := map[string]interface{}{
		"productName":               "SDK",
		"browserTitle":              "SDK",
		"customerConsoleTitle":      "客户后台",
		"operatorConsoleTitle":      "运营后台",
		"footer":                    "",
		"showVersion":               true,
		"timezone":                  timezone,
		"pageSize":                  20,
		"registrationEnabled":       false,
		"emailVerificationRequired": false,
		"trialDays":                 7,
		"trialDeviceLimit":          10,
		"trialMaxInstances":         10,
		"trialBandwidthMbps":        10,
		"alertWebhookUrl":           "",
		"mailEnabled":               false,
		"smtpHost":                  "",
		"smtpPort":                  587,
		"smtpUser":                  "",
		"smtpFrom":                  "",
		"consolePublicUrl":          "",
		"operatorNotifyEmail":       "",
		"backupEnabled":             false,
		"backupDirectory":           "",
		"backupTimeLocal":           "03:00",
		"backupRetentionDays":       7,
	}
	for k, v := range overrides {
		body[k] = v
	}
	raw, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return raw
}

func validOperatorSettingsBody(timezone string) []byte {
	return operatorSettingsBody(timezone, nil)
}

func getOperatorSettings(t *testing.T, srvURL, token string) *http.Response {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/operator/settings", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	return resp
}

func patchOperatorSettings(t *testing.T, srvURL, token string, body []byte) *http.Response {
	req, err := http.NewRequest(http.MethodPatch, srvURL+"/v1/operator/settings", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("patch settings: %v", err)
	}
	return resp
}

func putOperatorSettings(t *testing.T, srvURL, token string, body []byte) *http.Response {
	req, err := http.NewRequest(http.MethodPut, srvURL+"/v1/operator/settings", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("put settings: %v", err)
	}
	return resp
}

func setupOperatorHTTPServer(t *testing.T) (*pgxpool.Pool, string, string) {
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

	token := loginToken(t, srv.URL, []byte(operatorLoginJSON()))
	return pool, srv.URL, token
}

func TestGetOperatorSettingsReturnsStoredFields(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServer(t)

	putResp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("Europe/Berlin", map[string]interface{}{
		"registrationEnabled": true,
	}))
	putResp.Body.Close()
	if putResp.StatusCode != http.StatusNoContent {
		t.Fatalf("put status: %d", putResp.StatusCode)
	}

	getResp := getOperatorSettings(t, srvURL, token)
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("get status: %d", getResp.StatusCode)
	}
	var out struct {
		Timezone            string `json:"timezone"`
		RegistrationEnabled bool   `json:"registrationEnabled"`
	}
	if err := json.NewDecoder(getResp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Timezone != "Europe/Berlin" {
		t.Fatalf("timezone: %q", out.Timezone)
	}
	if !out.RegistrationEnabled {
		t.Fatal("expected registrationEnabled true")
	}
}

func TestPutOperatorSettingsRejectsEmptyTimezone(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET timezone = 'Europe/Berlin' WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	resp := putOperatorSettings(t, srvURL, token, validOperatorSettingsBody(""))
	assertInvalidBody(t, resp)

	var tz string
	if err := pool.QueryRow(ctx, "SELECT timezone FROM system_settings WHERE id = 1").Scan(&tz); err != nil {
		t.Fatalf("timezone: %v", err)
	}
	if tz != "Europe/Berlin" {
		t.Fatalf("timezone changed: %q", tz)
	}
}

func TestPutOperatorSettingsRejectsLocalTimezone(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET timezone = 'Europe/Berlin' WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	resp := putOperatorSettings(t, srvURL, token, validOperatorSettingsBody("Local"))
	assertInvalidBody(t, resp)

	var tz string
	if err := pool.QueryRow(ctx, "SELECT timezone FROM system_settings WHERE id = 1").Scan(&tz); err != nil {
		t.Fatalf("timezone: %v", err)
	}
	if tz != "Europe/Berlin" {
		t.Fatalf("timezone changed: %q", tz)
	}
}

func TestPutOperatorSettingsForbiddenForCustomer(t *testing.T) {
	pool, srvURL, _ := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET product_name = 'Shield' WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"cust","email":"cust@example.com","password":"secret-12"}`)))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	defer regResp.Body.Close()
	if regResp.StatusCode != http.StatusOK {
		t.Fatalf("register status: %d", regResp.StatusCode)
	}
	var regOut struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(regResp.Body).Decode(&regOut); err != nil {
		t.Fatalf("decode: %v", err)
	}

	body := operatorSettingsBody("UTC", map[string]interface{}{
		"productName":               "Hijack",
		"browserTitle":              "T",
		"customerConsoleTitle":      "T",
		"operatorConsoleTitle":      "T",
		"footer":                    "",
		"showVersion":               false,
		"pageSize":                  20,
		"registrationEnabled":       false,
		"emailVerificationRequired": false,
		"trialDays":                 1,
		"trialDeviceLimit":          1,
		"trialMaxInstances":         1,
		"trialBandwidthMbps":        1,
	})
	resp := putOperatorSettings(t, srvURL, regOut.Token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "forbidden" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var name string
	if err := pool.QueryRow(ctx, "SELECT product_name FROM system_settings WHERE id = 1").Scan(&name); err != nil {
		t.Fatalf("product_name: %v", err)
	}
	if name != "Shield" {
		t.Fatalf("product_name: %q", name)
	}
}

func TestPutOperatorSettingsRejectsZeroTrialFields(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `
		UPDATE system_settings SET
			trial_days = 7,
			trial_device_limit = 10,
			trial_concurrency = 100,
			trial_bandwidth_mbps = 10
		WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}

	cases := []struct {
		field string
		key   string
		col   string
		want  int
	}{
		{"trialDays", "trialDays", "trial_days", 7},
		{"trialDeviceLimit", "trialDeviceLimit", "trial_device_limit", 10},
		{"trialMaxInstances", "trialMaxInstances", "trial_max_instances", 10},
		{"trialBandwidthMbps", "trialBandwidthMbps", "trial_bandwidth_mbps", 10},
	}
	for _, tc := range cases {
		body := operatorSettingsBody("UTC", map[string]interface{}{
			"trialDays":          1,
			"trialDeviceLimit":   1,
			"trialMaxInstances":  1,
			"trialBandwidthMbps": 1,
		})
		var m map[string]interface{}
		if err := json.Unmarshal(body, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		m[tc.key] = 0
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		resp := putOperatorSettings(t, srvURL, token, raw)
		assertInvalidBody(t, resp)

		var stored int
		if err := pool.QueryRow(ctx, "SELECT "+tc.col+" FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
			t.Fatalf("%s: %v", tc.col, err)
		}
		if stored != tc.want {
			t.Fatalf("%s after %s: %d", tc.col, tc.field, stored)
		}
	}
}

func TestPutOperatorSettingsRejectsPageSize101(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET page_size = 25 WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"pageSize": 101,
	}))
	assertInvalidBody(t, resp)

	var stored int
	if err := pool.QueryRow(ctx, "SELECT page_size FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("page_size: %v", err)
	}
	if stored != 25 {
		t.Fatalf("page_size: %d", stored)
	}
}

func TestPutOperatorSettingsRejectsPageSize9(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET page_size = 25 WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"pageSize": 9,
	}))
	assertInvalidBody(t, resp)

	var stored int
	if err := pool.QueryRow(ctx, "SELECT page_size FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("page_size: %v", err)
	}
	if stored != 25 {
		t.Fatalf("page_size: %d", stored)
	}
}

func TestPutOperatorSettingsRejectsFooter513Runes(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET footer = 'keep' WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	footer513 := strings.Repeat("测", 513)
	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"footer": footer513,
	}))
	assertInvalidBody(t, resp)

	var stored string
	if err := pool.QueryRow(ctx, "SELECT footer FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("footer: %v", err)
	}
	if stored != "keep" {
		t.Fatalf("footer: %q", stored)
	}
}

func TestPutOperatorSettingsRejectsEmptyProductName(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET product_name = 'KeepName' WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"productName": "",
	}))
	assertInvalidBody(t, resp)

	var stored string
	if err := pool.QueryRow(ctx, "SELECT product_name FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("product_name: %v", err)
	}
	if stored != "KeepName" {
		t.Fatalf("product_name: %q", stored)
	}
}

func TestPutOperatorSettingsRejectsTitleFields65Runes(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `
		UPDATE system_settings SET
			browser_title = 'B',
			customer_console_title = 'C',
			operator_console_title = 'O'
		WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}

	long65 := strings.Repeat("测", 65)
	cases := []struct {
		field string
		key   string
		col   string
		want  string
	}{
		{"browserTitle", "browserTitle", "browser_title", "B"},
		{"customerConsoleTitle", "customerConsoleTitle", "customer_console_title", "C"},
		{"operatorConsoleTitle", "operatorConsoleTitle", "operator_console_title", "O"},
	}
	for _, tc := range cases {
		resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
			tc.key: long65,
		}))
		assertInvalidBody(t, resp)

		var stored string
		if err := pool.QueryRow(ctx, "SELECT "+tc.col+" FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
			t.Fatalf("%s: %v", tc.col, err)
		}
		if stored != tc.want {
			t.Fatalf("%s after %s: %q", tc.col, tc.field, stored)
		}
	}
}

func TestPutOperatorSettingsBrowserTitle64Runes(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	title64 := strings.Repeat("测", 64)
	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"browserTitle": title64,
	}))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT browser_title FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("browser_title: %v", err)
	}
	if stored != title64 {
		t.Fatalf("browser_title: %q", stored)
	}
}

func TestPutOperatorSettingsRejectsProductName65Runes(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET product_name = 'KeepName' WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	name65 := strings.Repeat("测", 65)
	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"productName": name65,
	}))
	assertInvalidBody(t, resp)

	var stored string
	if err := pool.QueryRow(ctx, "SELECT product_name FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("product_name: %v", err)
	}
	if stored != "KeepName" {
		t.Fatalf("product_name: %q", stored)
	}
}

func TestPutOperatorSettingsProductName64Runes(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	name64 := strings.Repeat("测", 64)
	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"productName": name64,
	}))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT product_name FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("product_name: %v", err)
	}
	if stored != name64 {
		t.Fatalf("product_name: %q", stored)
	}
}

func TestPutOperatorSettingsRejectsMissingField(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET product_name = 'KeepName' WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	body := validOperatorSettingsBody("UTC")
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	delete(m, "trialBandwidthMbps")
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	resp := putOperatorSettings(t, srvURL, token, raw)
	assertInvalidBody(t, resp)

	var name string
	if err := pool.QueryRow(ctx, "SELECT product_name FROM system_settings WHERE id = 1").Scan(&name); err != nil {
		t.Fatalf("product_name: %v", err)
	}
	if name != "KeepName" {
		t.Fatalf("product_name changed: %q", name)
	}
}

func TestPatchOperatorSettingsUpdatesSingleField(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `
		UPDATE system_settings SET
			product_name = 'KeepBase',
			console_public_url = 'not-a-valid-stored-url'
		WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}

	resp := patchOperatorSettings(t, srvURL, token, []byte(`{"productName":"NewName"}`))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var name, url string
	if err := pool.QueryRow(ctx, "SELECT product_name, console_public_url FROM system_settings WHERE id = 1").Scan(&name, &url); err != nil {
		t.Fatalf("row: %v", err)
	}
	if name != "NewName" {
		t.Fatalf("product_name: %q", name)
	}
	if url != "not-a-valid-stored-url" {
		t.Fatalf("console_public_url changed: %q", url)
	}
}

func TestPatchOperatorSettingsRejectsEmptyBody(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServer(t)
	resp := patchOperatorSettings(t, srvURL, token, []byte(`{}`))
	assertInvalidBody(t, resp)
}

func TestPutOperatorSettingsAcceptsConsolePublicURLWithoutScheme(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"consolePublicUrl": "panel.example.com",
	}))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT console_public_url FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("console_public_url: %v", err)
	}
	if stored != "https://panel.example.com" {
		t.Fatalf("console_public_url: %q", stored)
	}
}

func TestPutOperatorSettingsAcceptsAlertWebhookURLWithoutScheme(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"alertWebhookUrl": "hooks.example.com/alerts",
	}))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT alert_webhook_url FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("alert_webhook_url: %v", err)
	}
	if stored != "https://hooks.example.com/alerts" {
		t.Fatalf("alert_webhook_url: %q", stored)
	}
}

func TestPutOperatorSettingsAcceptsBackupTimeWithSeconds(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	resp := putOperatorSettings(t, srvURL, token, operatorSettingsBody("UTC", map[string]interface{}{
		"backupTimeLocal": "04:30:00",
	}))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT backup_time_local FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("backup_time_local: %v", err)
	}
	if stored != "04:30" {
		t.Fatalf("backup_time_local: %q", stored)
	}
}

func assertInvalidBody(t *testing.T, resp *http.Response) {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "invalid_body" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
}
