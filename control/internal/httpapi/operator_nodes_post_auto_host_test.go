package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPostOperatorNodeAutoGeneratesInternalHost(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-auto-host",
		"dialAddrs":["203.0.113.90"],
		"egressIps":["203.0.113.91"],
		"region":"cn"
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("host: %v", err)
	}
	if !strings.HasSuffix(stored, ".shield.internal") {
		t.Fatalf("host: %q", stored)
	}
	if !strings.HasPrefix(stored, "n-") {
		t.Fatalf("prefix: %q", stored)
	}
}