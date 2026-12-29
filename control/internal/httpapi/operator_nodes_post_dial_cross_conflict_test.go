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
		"dialAddrs":["203.0.113.52"],
		"egressIps":["203.0.113.53"],
		"dialAddrs6":["203.0.113.50"],
		"egressIps6":["203.0.113.54"],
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
		"dialAddrs":["203.0.113.63"],
		"egressIps":["203.0.113.64"],
		"dialAddrs6":["203.0.113.60"],
		"egressIps6":["203.0.113.65"],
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
		"dialAddrs":["203.0.113.70"],
		"egressIps":["203.0.113.71"],
		"dialAddrs6":["2001:db8::71"],
		"egressIps6":["2001:db8::73"],
		"region":"cn",
		"isp":""
	}`)
	assertDialAddrTakenNoKey(t, body)
}
