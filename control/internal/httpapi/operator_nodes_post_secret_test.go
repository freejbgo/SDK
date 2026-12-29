package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"

	"shield/control/internal/nodecredential"
)

func TestPostOperatorNodeStoresSecretHashNotPlaintext(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var logBuf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&logBuf)
	t.Cleanup(func() { log.SetOutput(prev) })

	body := []byte(`{
		"name":"node-p297",
		"host":"node-p297.example",
		"dialAddrs":["203.0.113.60"],
		"egressIps":["203.0.113.61"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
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
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !strings.HasPrefix(out.Secret, "nk_") {
		t.Fatalf("secret prefix: %q", out.Secret)
	}

	wantHash := nodecredential.HashPlaintext(out.Secret)
	var storedHash string
	if err := pool.QueryRow(ctx, "SELECT secret_hash FROM access_nodes WHERE id = $1", out.ID).Scan(&storedHash); err != nil {
		t.Fatalf("row: %v", err)
	}
	if storedHash != wantHash {
		t.Fatalf("secret_hash: %q want %q", storedHash, wantHash)
	}
	if len(storedHash) != 64 {
		t.Fatalf("hash len: %d", len(storedHash))
	}
	for _, c := range storedHash {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			t.Fatalf("hash not lowercase hex: %q", storedHash)
		}
	}
	if storedHash == out.Secret || strings.HasPrefix(storedHash, "nk_") {
		t.Fatalf("plaintext stored in secret_hash: %q", storedHash)
	}

	logText := logBuf.String()
	if strings.Contains(logText, out.Secret) {
		t.Fatalf("log contains secret plaintext: %s", logText)
	}
}
