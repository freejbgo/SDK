package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func rejectOperatorNodeIPv6OnlyWithoutOppositeLists(t *testing.T, body []byte) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	var nodesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	resp := postOperatorNode(t, srvURL, token, body)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "invalid_body" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	if strings.Contains(string(raw), "serverKeyPem") {
		t.Fatalf("body contains serverKeyPem: %s", raw)
	}

	var nodesAfter int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM access_nodes").Scan(&nodesAfter); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if nodesAfter != nodesBefore {
		t.Fatalf("access_nodes count: before %d after %d", nodesBefore, nodesAfter)
	}
}

func TestPostOperatorNodeRejectsIPv6OnlyOmittingDialAddrs6P334a(t *testing.T) {
	body := []byte(`{
		"name":"node-p334-a",
		"host":"node-p334-a.example",
		"dialAddrs":["2001:db8::1"],
		"egressIps":["2001:db8::2"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeIPv6OnlyWithoutOppositeLists(t, body)
}

func TestPostOperatorNodeRejectsIPv6OnlyEmptyDialAddrs6P334b(t *testing.T) {
	body := []byte(`{
		"name":"node-p334-b",
		"host":"node-p334-b.example",
		"dialAddrs":["2001:db8::1"],
		"egressIps":["2001:db8::2"],
		"dialAddrs6":[],
		"egressIps6":[],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeIPv6OnlyWithoutOppositeLists(t, body)
}

func TestPostOperatorNodeRejectsIPv6OnlyIPv4EgressOmittingDialAddrs6P334c(t *testing.T) {
	body := []byte(`{
		"name":"node-p334-c",
		"host":"node-p334-c.example",
		"dialAddrs":["2001:db8::1"],
		"egressIps":["203.0.113.40"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeIPv6OnlyWithoutOppositeLists(t, body)
}
