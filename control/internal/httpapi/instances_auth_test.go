package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"shield/control/internal/ca"
)

func assertAPIUnauthorized(t *testing.T, resp *http.Response) {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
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
	if errBody.Error.Code != "unauthorized" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
}

func assertAPINotFound(t *testing.T, resp *http.Response) {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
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
	if errBody.Error.Code != "not_found" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
}

func assertAPIError(t *testing.T, resp *http.Response, status int, code string) {
	defer resp.Body.Close()
	if resp.StatusCode != status {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Error.Code != code {
		t.Fatalf("code: %q", body.Error.Code)
	}
}

func getInstances(t *testing.T, srvURL, token string) *http.Response {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	return resp
}

func deleteInstanceByID(t *testing.T, srvURL, token, id string) *http.Response {
	req, err := http.NewRequest(http.MethodDelete, srvURL+"/v1/instances/"+id, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	return resp
}

func getInstanceByID(t *testing.T, srvURL, token, id string) *http.Response {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances/"+id, nil)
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

func TestGetInstancesUnauthorizedUppercaseBearer(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)
	upper := strings.ToUpper(token)
	assertAPIUnauthorized(t, getInstances(t, srvURL, upper))
}

func TestGetInstancesUnauthorizedShortBearer(t *testing.T) {
	_, srvURL, _, _ := setupCustomerHTTPServer(t)
	short := strings.Repeat("a", 63)
	assertAPIUnauthorized(t, getInstances(t, srvURL, short))
}

func TestGetInstancesUnauthorizedUnknownBearer(t *testing.T) {
	_, srvURL, _, _ := setupCustomerHTTPServer(t)
	unknown := strings.Repeat("a", 64)
	assertAPIUnauthorized(t, getInstances(t, srvURL, unknown))
}

func TestGetInstancesUnauthorizedWithoutBearer(t *testing.T) {
	_, srvURL, _, _ := setupCustomerHTTPServer(t)
	assertAPIUnauthorized(t, getInstances(t, srvURL, ""))
}

func TestGetInstancesRejectsInvalidLimit(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	for _, query := range []string{"limit=0", "limit=101", "limit=1.5", "limit="} {
		req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances?"+query, nil)
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := controlTestHTTPClient.Do(req)
		if err != nil {
			t.Fatalf("get %s: %v", query, err)
		}
		assertInvalidBody(t, resp)
	}
}

func TestGetInstancesLimitReturnsNextCursor(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	for _, name := range []string{"page-a", "page-b"} {
		resp := postInstance(t, srvURL, token, []byte(`{"name":"`+name+`"}`))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %s: %d", name, resp.StatusCode)
		}
	}

	req1, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances?limit=1", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req1.Header.Set("Authorization", "Bearer "+token)
	page1, err := controlTestHTTPClient.Do(req1)
	if err != nil {
		t.Fatalf("page1: %v", err)
	}
	defer page1.Body.Close()
	if page1.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", page1.StatusCode)
	}
	var out1 struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}
	if err := json.NewDecoder(page1.Body).Decode(&out1); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out1.Items) != 1 {
		t.Fatalf("items: %d", len(out1.Items))
	}
	if out1.NextCursor == "" {
		t.Fatal("nextCursor empty")
	}
	if out1.Items[0].Name != "page-a" {
		t.Fatalf("first item: %q", out1.Items[0].Name)
	}

	req2, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances?limit=1&cursor="+out1.NextCursor, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req2.Header.Set("Authorization", "Bearer "+token)
	page2, err := controlTestHTTPClient.Do(req2)
	if err != nil {
		t.Fatalf("page2: %v", err)
	}
	defer page2.Body.Close()
	if page2.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", page2.StatusCode)
	}
	var out2 struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := json.NewDecoder(page2.Body).Decode(&out2); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out2.Items) != 1 {
		t.Fatalf("items: %d", len(out2.Items))
	}
	if out2.Items[0].Name != "page-b" {
		t.Fatalf("second item: %q", out2.Items[0].Name)
	}
	if out2.Items[0].ID == out1.Items[0].ID {
		t.Fatal("duplicate page items")
	}
}

func TestDeleteInstanceNoContentWhenCAFilesCannotBeRemoved(t *testing.T) {
	pool, srvURL, token, caDir := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"sticky-ca"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	keyPath := ca.InstanceKeyPath(caDir, created.ID)
	pemBytes, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key: %v", err)
	}
	instancesDir := filepath.Join(caDir, "instances")
	if err := os.Chmod(instancesDir, 0o555); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(instancesDir, 0o700) })

	var logBuf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&logBuf)
	t.Cleanup(func() { log.SetOutput(prev) })

	resp := deleteInstanceByID(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instances WHERE id = $1", created.ID).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Fatal("instance row still present")
	}
	if _, err := os.Stat(keyPath); err != nil {
		t.Fatalf("key should remain: %v", err)
	}
	logText := logBuf.String()
	if strings.Contains(logText, "BEGIN") {
		t.Fatalf("log contains PEM marker: %s", logText)
	}
	if strings.Contains(logText, string(pemBytes)) {
		t.Fatal("log contains PEM bytes")
	}
}

func TestDeleteInstanceRemovesClientCAFiles(t *testing.T) {
	_, srvURL, token, caDir := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"ca-purge"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !ca.InstanceCAExists(caDir, uuid.MustParse(created.ID)) {
		t.Fatal("CA files missing before delete")
	}

	resp := deleteInstanceByID(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	if _, err := os.Stat(ca.InstanceKeyPath(caDir, created.ID)); !os.IsNotExist(err) {
		t.Fatalf("key file still present: %v", err)
	}
	if _, err := os.Stat(ca.InstanceCertPath(caDir, created.ID)); !os.IsNotExist(err) {
		t.Fatalf("cert file still present: %v", err)
	}
}

func TestDeleteExpiredInstanceReturnsNoContent(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"expired-del"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired' WHERE id = $1", created.ID); err != nil {
		t.Fatalf("update: %v", err)
	}
	var stored string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", created.ID).Scan(&stored); err != nil {
		t.Fatalf("status: %v", err)
	}
	if stored != "expired" {
		t.Fatalf("db status: %q", stored)
	}

	resp := deleteInstanceByID(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instances WHERE id = $1", created.ID).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Fatal("instance row still present")
	}
}

func TestDeleteDisabledInstanceReturnsNoContent(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"disabled-del"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled' WHERE id = $1", created.ID); err != nil {
		t.Fatalf("update: %v", err)
	}
	var stored string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", created.ID).Scan(&stored); err != nil {
		t.Fatalf("status: %v", err)
	}
	if stored != "disabled" {
		t.Fatalf("db status: %q", stored)
	}

	resp := deleteInstanceByID(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instances WHERE id = $1", created.ID).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Fatal("instance row still present")
	}
}

func TestDeleteMissingInstanceNotFound(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	other := postInstance(t, srvURL, token, []byte(`{"name":"keep-me"}`))
	defer other.Body.Close()
	var kept struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(other.Body).Decode(&kept); err != nil {
		t.Fatalf("decode: %v", err)
	}

	missing := uuid.New().String()
	assertAPINotFound(t, deleteInstanceByID(t, srvURL, token, missing))

	var n int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instances WHERE id = $1", kept.ID).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatal("kept instance removed")
	}
}

func TestDeleteOtherCustomerInstanceNotFound(t *testing.T) {
	pool, srvURL, token, caDir := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"victim"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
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
		t.Fatalf("decode reg: %v", err)
	}

	assertAPINotFound(t, deleteInstanceByID(t, srvURL, regOut.Token, created.ID))

	var n int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instances WHERE id = $1", created.ID).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatal("instance row removed")
	}
	if !ca.InstanceCAExists(caDir, uuid.MustParse(created.ID)) {
		t.Fatal("client CA files missing")
	}
}

func TestDeleteInstanceReturnsNoContent(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"to-delete"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := deleteInstanceByID(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var n int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM instances WHERE id = $1", created.ID).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Fatal("instance row still present")
	}
}

func TestGetInstancesIncludesExpiredInstance(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"only-expired"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired' WHERE id = $1", created.ID); err != nil {
		t.Fatalf("update: %v", err)
	}
	var stored string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", created.ID).Scan(&stored); err != nil {
		t.Fatalf("db status: %v", err)
	}
	if stored != "expired" {
		t.Fatalf("db status: %q", stored)
	}

	resp := getInstances(t, srvURL, token)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var listOut struct {
		Items []struct {
			Status string `json:"status"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listOut); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(listOut.Items) != 1 {
		t.Fatalf("items: %d", len(listOut.Items))
	}
	if listOut.Items[0].Status != "expired" {
		t.Fatalf("item status: %q", listOut.Items[0].Status)
	}
}

func TestGetInstanceExpiredStatus(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"expired-one"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired' WHERE id = $1", created.ID); err != nil {
		t.Fatalf("update: %v", err)
	}
	var stored string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", created.ID).Scan(&stored); err != nil {
		t.Fatalf("db status: %v", err)
	}
	if stored != "expired" {
		t.Fatalf("db status: %q", stored)
	}

	resp := getInstanceByID(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Status != "expired" {
		t.Fatalf("body status: %q", out.Status)
	}
}

func TestGetInstancesIncludesDisabledInstance(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"only-disabled"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled' WHERE id = $1", created.ID); err != nil {
		t.Fatalf("update: %v", err)
	}
	var stored string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", created.ID).Scan(&stored); err != nil {
		t.Fatalf("db status: %v", err)
	}
	if stored != "disabled" {
		t.Fatalf("db status: %q", stored)
	}

	resp := getInstances(t, srvURL, token)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var listOut struct {
		Items []struct {
			Status string `json:"status"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listOut); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(listOut.Items) != 1 {
		t.Fatalf("items: %d", len(listOut.Items))
	}
	if listOut.Items[0].Status != "disabled" {
		t.Fatalf("item status: %q", listOut.Items[0].Status)
	}
}

func TestGetInstanceDisabledStatus(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"disabled-one"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled' WHERE id = $1", created.ID); err != nil {
		t.Fatalf("update: %v", err)
	}
	var stored string
	if err := pool.QueryRow(ctx, "SELECT status FROM instances WHERE id = $1", created.ID).Scan(&stored); err != nil {
		t.Fatalf("db status: %v", err)
	}
	if stored != "disabled" {
		t.Fatalf("db status: %q", stored)
	}

	resp := getInstanceByID(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Status != "disabled" {
		t.Fatalf("body status: %q", out.Status)
	}
}

func TestGetInstanceMissingNotFound(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)
	missing := uuid.New().String()
	assertAPINotFound(t, getInstanceByID(t, srvURL, token, missing))
}

func TestGetInstanceOtherCustomerNotFound(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"owned"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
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
		t.Fatalf("decode reg: %v", err)
	}

	assertAPINotFound(t, getInstanceByID(t, srvURL, regOut.Token, created.ID))
}

func TestGetInstanceByIDUppercaseUUID(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"uuid-case"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	upper := strings.ToUpper(created.ID)
	resp := getInstanceByID(t, srvURL, token, upper)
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
	if out.ID != created.ID {
		t.Fatalf("id: got %q want %q", out.ID, created.ID)
	}
}
