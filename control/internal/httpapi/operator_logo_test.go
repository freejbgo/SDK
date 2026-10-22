package httpapi_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"mime/multipart"
	"net/http"
	"testing"
)

// 1×1 PNG
var testPNG, _ = base64.StdEncoding.DecodeString(
	"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==",
)

func putOperatorLogo(t *testing.T, srvURL, token string, png []byte) *http.Response {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", "logo.png")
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
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put logo: %v", err)
	}
	return resp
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
