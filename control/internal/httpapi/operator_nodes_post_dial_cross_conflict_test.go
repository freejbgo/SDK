package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func assertDialAddrTakenNoKey(t *testing.T, body []byte) {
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
	if resp.StatusCode != http.StatusConflict {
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
	if errBody.Error.Code != "dial_addr_taken" {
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

func TestPostOperatorNodeDialAddr6HitsExistingDialAddr(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNode(t, pool, ctx, "existing-p412", "existing-p412.example", "203.0.113.50", "203.0.113.51")

	body := []byte(`{
		"name":"node-p412",
		"host":"node-p412.example",
		"dialAddr":"2001:db8::50",
		"egressIp":"2001:db8::51",
		"dialAddr6":"203.0.113.50",
		"egressIp6":"203.0.113.52",
		"region":"cn",
		"isp":""
	}`)
	assertDialAddrTakenNoKey(t, body)
}

func TestPostOperatorNodeDialAddr6HitsExistingDialAddr6(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNodeAddrs(t, pool, ctx, "existing-p413", "existing-p413.example",
		"2001:db8::60", "2001:db8::61", "203.0.113.60", "203.0.113.62")

	body := []byte(`{
		"name":"node-p413",
		"host":"node-p413.example",
		"dialAddr":"2001:db8::61",
		"egressIp":"2001:db8::62",
		"dialAddr6":"203.0.113.60",
		"egressIp6":"203.0.113.63",
		"region":"cn",
		"isp":""
	}`)
	assertDialAddrTakenNoKey(t, body)
}

func TestPostOperatorNodeDialAddrHitsExistingDialAddr6(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNodeAddrs(t, pool, ctx, "existing-p414", "existing-p414.example",
		"2001:db8::70", "2001:db8::71", "203.0.113.70", "2001:db8::72")

	body := []byte(`{
		"name":"node-p414",
		"host":"node-p414.example",
		"dialAddr":"203.0.113.70",
		"egressIp":"203.0.113.71",
		"dialAddr6":"2001:db8::71",
		"egressIp6":"2001:db8::73",
		"region":"cn",
		"isp":""
	}`)
	assertDialAddrTakenNoKey(t, body)
}
