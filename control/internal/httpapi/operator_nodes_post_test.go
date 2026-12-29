package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/ca"
)

func setupOperatorHTTPServerWithCA(t *testing.T) (*pgxpool.Pool, string, string) {
	caDir := t.TempDir()
	t.Setenv("CA_DIR", caDir)
	if err := ca.EnsureServerCAOnStartup(caDir); err != nil {
		t.Fatalf("server ca: %v", err)
	}
	return setupOperatorHTTPServer(t)
}

func postOperatorNode(t *testing.T, srvURL, token string, body []byte) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/nodes", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	return resp
}

func TestPostOperatorNodeSuccessServerKeyPemOnce(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)

	body := []byte(`{
		"name":"node-p292",
		"host":"node-p292.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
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
		ID            string `json:"id"`
		Secret        string `json:"secret"`
		ServerCertPem string `json:"serverCertPem"`
		ServerKeyPem  string `json:"serverKeyPem"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if out.ID == "" || out.Secret == "" || out.ServerCertPem == "" || out.ServerKeyPem == "" {
		t.Fatalf("missing fields: %+v", out)
	}
	if strings.Count(string(raw), out.ServerKeyPem) != 1 {
		t.Fatalf("serverKeyPem appears more than once in body")
	}
}
