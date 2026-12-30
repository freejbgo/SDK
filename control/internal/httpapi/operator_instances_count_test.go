package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGetOperatorInstancesReturnsAllTwentyOne(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true, page_size = 10 WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	regResp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/register", "application/json", bytes.NewReader([]byte(`{"loginName":"many_op","email":"many-op@example.com","password":"secret-12"}`)))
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

	for i := 0; i < 21; i++ {
		resp := postInstance(t, srvURL, regOut.Token, []byte(fmt.Sprintf(`{"name":"inst-%02d"}`, i)))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %d: %d", i, resp.StatusCode)
		}
	}

	list := getOperatorInstances(t, srvURL, opToken)
	defer list.Body.Close()
	raw, err := io.ReadAll(list.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(raw), "nextCursor") {
		t.Fatalf("unexpected nextCursor")
	}
	var out struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 21 {
		t.Fatalf("items: %d", len(out.Items))
	}
}
