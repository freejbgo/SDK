package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func writeTestSDKPackage(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir sdk: %v", err)
	}
	zipPath := filepath.Join(dir, "shield-sdk.zip")
	if err := os.WriteFile(zipPath, []byte("PK-test-zip-bytes"), 0o644); err != nil {
		t.Fatalf("write zip: %v", err)
	}
	meta := []byte(`{"version":"test-1","filename":"shield-sdk.zip","sha256":"abc","sizeBytes":18}`)
	if err := os.WriteFile(filepath.Join(dir, "shield-sdk.json"), meta, 0o644); err != nil {
		t.Fatalf("write meta: %v", err)
	}
	t.Setenv("SDK_PACKAGE_PATH", zipPath)
}

func TestSDKPackageCustomerInfoAndDownload(t *testing.T) {
	dir := t.TempDir()
	writeTestSDKPackage(t, dir)

	pool, srvURL, _ := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "sdk-dl@example.com")

	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/sdk/package/info", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("info: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("info status: %d", resp.StatusCode)
	}
	var info struct {
		Version   string `json:"version"`
		Filename  string `json:"filename"`
		SizeBytes int64  `json:"sizeBytes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if info.Version != "test-1" || info.Filename != "shield-sdk.zip" {
		t.Fatalf("unexpected meta: %+v", info)
	}

	req2, err := http.NewRequest(http.MethodGet, srvURL+"/v1/sdk/package", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req2.Header.Set("Authorization", "Bearer "+custToken)
	resp2, err := controlTestHTTPClient.Do(req2)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("download status: %d", resp2.StatusCode)
	}
	body, _ := io.ReadAll(resp2.Body)
	if string(body) != "PK-test-zip-bytes" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestSDKPackageOperatorDownload(t *testing.T) {
	dir := t.TempDir()
	writeTestSDKPackage(t, dir)

	_, srvURL, opToken := setupOperatorHTTPServer(t)

	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/sdk/package", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download status: %d", resp.StatusCode)
	}
}

func TestSDKPackageDownloadTicket(t *testing.T) {
	dir := t.TempDir()
	writeTestSDKPackage(t, dir)

	pool, srvURL, _ := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "sdk-ticket@example.com")

	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/sdk/package/download-ticket", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("ticket: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ticket status: %d", resp.StatusCode)
	}
	var out struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Path == "" {
		t.Fatal("empty path")
	}

	req2, err := http.NewRequest(http.MethodGet, srvURL+out.Path, nil)
	if err != nil {
		t.Fatalf("request2: %v", err)
	}
	resp2, err := controlTestHTTPClient.Do(req2)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("download status: %d", resp2.StatusCode)
	}
	body, _ := io.ReadAll(resp2.Body)
	if string(body) != "PK-test-zip-bytes" {
		t.Fatalf("body: %q", body)
	}

	req3, err := http.NewRequest(http.MethodGet, srvURL+out.Path, nil)
	if err != nil {
		t.Fatalf("request3: %v", err)
	}
	resp3, err := controlTestHTTPClient.Do(req3)
	if err != nil {
		t.Fatalf("reuse: %v", err)
	}
	resp3.Body.Close()
	if resp3.StatusCode != http.StatusUnauthorized {
		t.Fatalf("reuse status: %d", resp3.StatusCode)
	}
}

func TestSDKPackageUnauthenticatedForbidden(t *testing.T) {
	dir := t.TempDir()
	writeTestSDKPackage(t, dir)
	_, srvURL, _ := setupOperatorHTTPServer(t)

	resp, err := controlTestHTTPClient.Get(srvURL + "/v1/sdk/package/info")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}