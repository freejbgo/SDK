package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"testing"
)

func putOperatorFaviconMultipart(t *testing.T, srvURL, token, fieldName string, png []byte) *http.Response {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(fieldName, "favicon.png")
	if err != nil {
		t.Fatalf("form file: %v", err)
	}
	if _, err := part.Write(png); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	req, err := http.NewRequest(http.MethodPut, srvURL+"/v1/operator/settings/favicon", &buf)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("put favicon: %v", err)
	}
	return resp
}

func putOperatorFavicon(t *testing.T, srvURL, token string, png []byte) *http.Response {
	return putOperatorFaviconMultipart(t, srvURL, token, "file", png)
}

func TestPutOperatorFaviconRejectsWrongMultipartField(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	save := putOperatorFavicon(t, srvURL, token, testPNG)
	save.Body.Close()

	resp := putOperatorFaviconMultipart(t, srvURL, token, "image", testPNG)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnsupportedMediaType {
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
	if errBody.Error.Code != "unsupported_media_type" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var stored []byte
	if err := pool.QueryRow(ctx, "SELECT favicon FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("favicon: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatal("favicon changed")
	}
}

func TestPutOperatorFaviconForbiddenForCustomer(t *testing.T) {
	pool, srvURL, _ := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	opToken := loginToken(t, srvURL, []byte(`{"loginName":"admin","password":"op-secret-91"}`))
	save := putOperatorFavicon(t, srvURL, opToken, testPNG)
	save.Body.Close()

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"cust","email":"cust@example.com","password":"secret-12"}`)))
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

	other := append([]byte{}, testPNG...)
	other[len(other)-1] ^= 0xff
	custResp := putOperatorFavicon(t, srvURL, regOut.Token, other)
	defer custResp.Body.Close()
	if custResp.StatusCode != http.StatusForbidden {
		t.Fatalf("status: %d", custResp.StatusCode)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(custResp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "forbidden" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var stored []byte
	if err := pool.QueryRow(ctx, "SELECT favicon FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("favicon: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatal("favicon changed")
	}
}

var testICO = []byte{0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x01, 0x00}

func TestPutOperatorFaviconSavesICO(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	resp := putOperatorFavicon(t, srvURL, token, testICO)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var stored []byte
	if err := pool.QueryRow(ctx, "SELECT favicon FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("favicon: %v", err)
	}
	if !bytes.Equal(stored, testICO) {
		t.Fatal("favicon bytes mismatch")
	}
}

func TestPutOperatorFaviconRejectsBadPNGMagic(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	save := putOperatorFavicon(t, srvURL, token, testPNG)
	save.Body.Close()

	bad := []byte("not-a-valid-favicon!!")
	resp := putOperatorFavicon(t, srvURL, token, bad)
	assertInvalidBody(t, resp)

	var stored []byte
	if err := pool.QueryRow(ctx, "SELECT favicon FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("favicon: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatal("favicon changed")
	}
}

func TestPutOperatorFaviconRejectsOversizedFile(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	save := putOperatorFavicon(t, srvURL, token, testPNG)
	save.Body.Close()

	oversized := make([]byte, 512<<10+1)
	copy(oversized, testPNG)
	resp := putOperatorFavicon(t, srvURL, token, oversized)
	assertInvalidBody(t, resp)

	var stored []byte
	if err := pool.QueryRow(ctx, "SELECT favicon FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("favicon: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatal("favicon changed")
	}
}

func TestPutOperatorFaviconSavesPNG(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	resp := putOperatorFavicon(t, srvURL, token, testPNG)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control: %q", resp.Header.Get("Cache-Control"))
	}

	var stored []byte
	var contentType *string
	if err := pool.QueryRow(ctx, "SELECT favicon, favicon_content_type FROM system_settings WHERE id = 1").Scan(&stored, &contentType); err != nil {
		t.Fatalf("favicon: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatalf("favicon bytes mismatch")
	}
	if contentType == nil || *contentType != "image/png" {
		t.Fatalf("favicon_content_type: %v", contentType)
	}
}

func TestGetBrandingFaviconContentTypeICO(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	resp := putOperatorFavicon(t, srvURL, token, testICO)
	resp.Body.Close()

	getResp, err := controlTestHTTPClient.Get(srvURL + "/v1/branding/favicon")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", getResp.StatusCode)
	}
	if getResp.Header.Get("Content-Type") != "image/x-icon" {
		t.Fatalf("Content-Type: %q", getResp.Header.Get("Content-Type"))
	}

	var contentType *string
	if err := pool.QueryRow(ctx, "SELECT favicon_content_type FROM system_settings WHERE id = 1").Scan(&contentType); err != nil {
		t.Fatalf("favicon_content_type: %v", err)
	}
	if contentType == nil || *contentType != "image/x-icon" {
		t.Fatalf("db content type: %v", contentType)
	}
}

func TestGetBrandingFaviconContentTypePNG(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServer(t)

	resp := putOperatorFavicon(t, srvURL, token, testPNG)
	resp.Body.Close()

	getResp, err := controlTestHTTPClient.Get(srvURL + "/v1/branding/favicon")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", getResp.StatusCode)
	}
	if getResp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("Content-Type: %q", getResp.Header.Get("Content-Type"))
	}
}
