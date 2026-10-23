package httpapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func postInstanceKeys(t *testing.T, srvURL, token, instanceID string) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/instances/"+instanceID+"/keys", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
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
