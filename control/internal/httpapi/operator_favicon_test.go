package httpapi_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"testing"
)

func putOperatorFavicon(t *testing.T, srvURL, token string, png []byte) *http.Response {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", "favicon.png")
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
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("put favicon: %v", err)
	}
	return resp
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
