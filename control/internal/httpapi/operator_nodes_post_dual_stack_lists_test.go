package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func rejectOperatorNodeBadRequestBody(t *testing.T, body []byte) {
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

func assertNoV6DialRows(t *testing.T, pool *pgxpool.Pool, nodeID string) {
	ctx := context.Background()
	var v6Count int
	err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM node_dial_addresses WHERE node_id = $1 AND family(addr) = 6
	`, nodeID).Scan(&v6Count)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if v6Count != 0 {
		t.Fatalf("expected no v6 dial rows, got %d", v6Count)
	}
}

func TestPostOperatorNodeEmptyDialAddrs6ListsP371(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)

	body := []byte(`{
		"name":"node-p371",
		"host":"node-p371.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":[],
		"egressIps6":[],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	assertNoV6DialRows(t, pool, out.ID)
}

func TestPostOperatorNodeOmittingDialAddrs6P372(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)

	body := []byte(`{
		"name":"node-p372",
		"host":"node-p372.example",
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
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	assertNoV6DialRows(t, pool, out.ID)
}

func TestPostOperatorNodeRejectsLegacyDialAddr6Field(t *testing.T) {
	body := []byte(`{
		"name":"node-null-dial",
		"host":"null-dial.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"region":"cn",
		"dialAddr6":null
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsLegacyEgressIp6Field(t *testing.T) {
	body := []byte(`{
		"name":"node-null-egress",
		"host":"null-egress.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"region":"cn",
		"egressIp6":null
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsDialAddrs6WithoutEgressIps6P375(t *testing.T) {
	body := []byte(`{
		"name":"node-p375",
		"host":"node-p375.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["2001:db8::1"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsEgressIps6WithoutDialAddrs6P376(t *testing.T) {
	body := []byte(`{
		"name":"node-p376",
		"host":"node-p376.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"egressIps6":["203.0.113.40"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsMissingEgressIps6KeyP377(t *testing.T) {
	body := []byte(`{
		"name":"node-p377",
		"host":"node-p377.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["2001:db8::1"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsMissingDialAddrs6KeyP378(t *testing.T) {
	body := []byte(`{
		"name":"node-p378",
		"host":"node-p378.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"egressIps6":["203.0.113.40"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsSameFamilyDialAddrs6IPv4P379a(t *testing.T) {
	body := []byte(`{
		"name":"node-p379a",
		"host":"node-p379a.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["203.0.113.20"],
		"egressIps6":["203.0.113.21"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsSameFamilyDialAddrs6IPv6P379b(t *testing.T) {
	body := []byte(`{
		"name":"node-p379b",
		"host":"node-p379b.example",
		"dialAddrs":["2001:db8::1"],
		"egressIps":["2001:db8::2"],
		"dialAddrs6":["2001:db8::3"],
		"egressIps6":["2001:db8::4"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsMappedSameFamilyDialAddrs6P380(t *testing.T) {
	body := []byte(`{
		"name":"node-p380",
		"host":"node-p380.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["::ffff:203.0.113.30"],
		"egressIps6":["::ffff:203.0.113.31"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsMismatchedEgressIps6FamilyP381a(t *testing.T) {
	body := []byte(`{
		"name":"node-p381a",
		"host":"node-p381a.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["203.0.113.40"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeRejectsMismatchedEgressIps6FamilyP381b(t *testing.T) {
	body := []byte(`{
		"name":"node-p381b",
		"host":"node-p381b.example",
		"dialAddrs":["2001:db8::1"],
		"egressIps":["2001:db8::2"],
		"dialAddrs6":["203.0.113.20"],
		"egressIps6":["2001:db8::40"],
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeBadRequestBody(t, body)
}

func TestPostOperatorNodeAcceptsMixedDialAddrsWithoutDialAddrs6P382(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)
	body := []byte(`{
		"name":"node-p382",
		"host":"node-p382.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["2001:db8::9"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}
