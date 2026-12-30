package httpapi_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"testing"
)

// 1×1 PNG
var testPNG, _ = base64.StdEncoding.DecodeString(
	"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==",
)

func putOperatorLogoMultipart(t *testing.T, srvURL, token, fieldName string, png []byte) *http.Response {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(fieldName, "logo.png")
	if err != nil {
		t.Fatalf("form file: %v", err)
	}
	if _, err := part.Write(png); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	req, err := http.NewRequest(http.MethodPut, srvURL+"/v1/operator/settings/logo", &buf)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("put logo: %v", err)
	}
	return resp
}

func putOperatorLogo(t *testing.T, srvURL, token string, png []byte) *http.Response {
	return putOperatorLogoMultipart(t, srvURL, token, "file", png)
}

func TestPutOperatorLogoRejectsWrongMultipartField(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	save := putOperatorLogo(t, srvURL, token, testPNG)
	save.Body.Close()

	resp := putOperatorLogoMultipart(t, srvURL, token, "image", testPNG)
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
	if err := pool.QueryRow(ctx, "SELECT logo_png FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("logo_png: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatal("logo_png changed")
	}
}

func TestPutOperatorLogoForbiddenForCustomer(t *testing.T) {
	pool, srvURL, _ := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	opToken := loginToken(t, srvURL, []byte(`{"loginName":"admin","password":"op-secret-91"}`))
	resp := putOperatorLogo(t, srvURL, opToken, testPNG)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("operator upload status: %d", resp.StatusCode)
	}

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

	otherPNG := testPNG
	if len(otherPNG) > 8 {
		otherPNG = append([]byte{}, otherPNG...)
		otherPNG[len(otherPNG)-1] ^= 0xff
	}
	custResp := putOperatorLogo(t, srvURL, regOut.Token, otherPNG)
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
	if err := pool.QueryRow(ctx, "SELECT logo_png FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("logo_png: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatal("logo_png changed")
	}
}

func TestGetBrandingLogoNotFoundWhenMissing(t *testing.T) {
	_, srvURL, _ := setupOperatorHTTPServer(t)

	resp, err := controlTestHTTPClient.Get(srvURL + "/v1/branding/logo")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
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

func TestGetBrandingLogoContentTypePNG(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServer(t)

	resp := putOperatorLogo(t, srvURL, token, testPNG)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("upload status: %d", resp.StatusCode)
	}

	getResp, err := controlTestHTTPClient.Get(srvURL + "/v1/branding/logo")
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

func TestPutOperatorLogoRejectsOversizedFile(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	opToken := token
	save := putOperatorLogo(t, srvURL, opToken, testPNG)
	save.Body.Close()
	if save.StatusCode != http.StatusNoContent {
		t.Fatalf("save status: %d", save.StatusCode)
	}

	oversized := make([]byte, 512<<10+1)
	copy(oversized, testPNG)
	resp := putOperatorLogo(t, srvURL, token, oversized)
	assertInvalidBody(t, resp)

	var stored []byte
	if err := pool.QueryRow(ctx, "SELECT logo_png FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("logo_png: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatal("logo_png changed")
	}
}

func TestPutOperatorLogoRejectsBadPNGMagic(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	save := putOperatorLogo(t, srvURL, token, testPNG)
	save.Body.Close()

	bad := []byte("not-a-png-file-content!!")
	resp := putOperatorLogo(t, srvURL, token, bad)
	assertInvalidBody(t, resp)

	var stored []byte
	if err := pool.QueryRow(ctx, "SELECT logo_png FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("logo_png: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatal("logo_png changed")
	}
}

func TestPutOperatorLogoSavesPNG(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServer(t)
	ctx := context.Background()

	resp := putOperatorLogo(t, srvURL, token, testPNG)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status: %d body: %s", resp.StatusCode, body)
	}
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control: %q", resp.Header.Get("Cache-Control"))
	}

	var stored []byte
	if err := pool.QueryRow(ctx, "SELECT logo_png FROM system_settings WHERE id = 1").Scan(&stored); err != nil {
		t.Fatalf("logo_png: %v", err)
	}
	if !bytes.Equal(stored, testPNG) {
		t.Fatalf("logo_png length %d, want %d", len(stored), len(testPNG))
	}
}
