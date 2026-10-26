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

func rejectOperatorNodeSecondPairBody(t *testing.T, body []byte) {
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

func assertSecondAddrsNull(t *testing.T, pool *pgxpool.Pool, nodeID string) {
	ctx := context.Background()
	var dial6Null, egress6Null bool
	err := pool.QueryRow(ctx, `
		SELECT dial_addr6 IS NULL, egress_ip6 IS NULL FROM access_nodes WHERE id = $1
	`, nodeID).Scan(&dial6Null, &egress6Null)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if !dial6Null || !egress6Null {
		t.Fatalf("second addrs not null: dial6=%v egress6=%v", dial6Null, egress6Null)
	}
}

func TestPostOperatorNodeSecondPairEmptyStringsStoreNull(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)

	body := []byte(`{
		"name":"node-p371",
		"host":"node-p371.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"dialAddr6":"",
		"egressIp6":"",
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
	assertSecondAddrsNull(t, pool, out.ID)
}

func TestPostOperatorNodeOmittingSecondPairStoresNull(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)

	body := []byte(`{
		"name":"node-p372",
		"host":"node-p372.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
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
	assertSecondAddrsNull(t, pool, out.ID)
}

func TestPostOperatorNodeRejectsNullDialAddr6Only(t *testing.T) {
	body := []byte(`{
		"name":"node-null-dial",
		"host":"null-dial.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"region":"cn",
		"dialAddr6":null
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsNullEgressIP6Only(t *testing.T) {
	body := []byte(`{
		"name":"node-null-egress",
		"host":"null-egress.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"region":"cn",
		"egressIp6":null
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsDialAddr6OnlyNonempty(t *testing.T) {
	body := []byte(`{
		"name":"node-p375",
		"host":"node-p375.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"dialAddr6":"2001:db8::1",
		"egressIp6":"",
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsEgressIP6OnlyNonempty(t *testing.T) {
	body := []byte(`{
		"name":"node-p376",
		"host":"node-p376.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"dialAddr6":"",
		"egressIp6":"203.0.113.40",
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsMissingEgressIP6Key(t *testing.T) {
	body := []byte(`{
		"name":"node-p377",
		"host":"node-p377.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"dialAddr6":"2001:db8::1",
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsMissingDialAddr6Key(t *testing.T) {
	body := []byte(`{
		"name":"node-p378",
		"host":"node-p378.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"egressIp6":"203.0.113.40",
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsSameFamilySecondPairIPv4(t *testing.T) {
	body := []byte(`{
		"name":"node-p379a",
		"host":"node-p379a.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"dialAddr6":"203.0.113.20",
		"egressIp6":"203.0.113.21",
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsSameFamilySecondPairIPv6(t *testing.T) {
	body := []byte(`{
		"name":"node-p379b",
		"host":"node-p379b.example",
		"dialAddr":"2001:db8::1",
		"egressIp":"2001:db8::2",
		"dialAddr6":"2001:db8::3",
		"egressIp6":"2001:db8::4",
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsMappedSameFamilySecondPair(t *testing.T) {
	body := []byte(`{
		"name":"node-p380",
		"host":"node-p380.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"dialAddr6":"::ffff:203.0.113.30",
		"egressIp6":"::ffff:203.0.113.31",
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsMismatchedEgressIP6FamilyIPv4Dial6(t *testing.T) {
	body := []byte(`{
		"name":"node-p381a",
		"host":"node-p381a.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"dialAddr6":"2001:db8::1",
		"egressIp6":"203.0.113.40",
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeRejectsMismatchedEgressIP6FamilyIPv6Dial6(t *testing.T) {
	body := []byte(`{
		"name":"node-p381b",
		"host":"node-p381b.example",
		"dialAddr":"2001:db8::1",
		"egressIp":"2001:db8::2",
		"dialAddr6":"203.0.113.20",
		"egressIp6":"2001:db8::40",
		"region":"cn",
		"isp":""
	}`)
	rejectOperatorNodeSecondPairBody(t, body)
}

func TestPostOperatorNodeAcceptsMixedFirstPairWithoutSecond(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)
	body := []byte(`{
		"name":"node-p382",
		"host":"node-p382.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"2001:db8::9",
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}
