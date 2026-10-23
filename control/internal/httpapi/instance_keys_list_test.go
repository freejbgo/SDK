package httpapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func getInstanceKeys(t *testing.T, srvURL, token, instanceID string) *http.Response {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances/"+instanceID+"/keys", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	return resp
}

func TestListInstanceKeysOmitsPlaintextAndNullRevokedAt(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"list-keys"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	post := postInstanceKeys(t, srvURL, token, created.ID)
	defer post.Body.Close()
	var keyOut struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(post.Body).Decode(&keyOut); err != nil {
		t.Fatalf("decode post: %v", err)
	}

	list := getInstanceKeys(t, srvURL, token, created.ID)
	defer list.Body.Close()
	if list.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", list.StatusCode)
	}
	raw, err := io.ReadAll(list.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(raw), keyOut.Key) {
		t.Fatalf("list body contains key plaintext")
	}
	if strings.Contains(string(raw), `"key"`) {
		t.Fatalf("list body contains key field")
	}

	var out struct {
		Items []struct {
			ID        string          `json:"id"`
			Prefix    string          `json:"prefix"`
			CreatedAt string          `json:"createdAt"`
			RevokedAt json.RawMessage `json:"revokedAt"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if string(out.Items[0].RevokedAt) != "null" {
		t.Fatalf("revokedAt: %s", out.Items[0].RevokedAt)
	}
}
