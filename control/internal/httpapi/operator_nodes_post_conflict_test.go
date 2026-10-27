package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func assertPostOperatorNodeConflict(t *testing.T, body []byte, wantCode string) {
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
		t.Fatalf("status: %d want 409 body=%s", resp.StatusCode, raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != wantCode {
		t.Fatalf("code: %q want %q", errBody.Error.Code, wantCode)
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

func assertPostOperatorNodeBadRequestNotCode(t *testing.T, body []byte, forbiddenCode string) {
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
	if strings.Contains(string(raw), forbiddenCode) {
		t.Fatalf("body contains forbidden code %q: %s", forbiddenCode, raw)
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

func TestPostOperatorNodeNameConflictP415(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "same-name", "one.example", "203.0.113.41", "203.0.113.42")

	body := []byte(`{
		"name":"same-name",
		"host":"two.example",
		"dialAddr":"203.0.113.42",
		"egressIp":"203.0.113.43",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "name_taken")
}

func TestPostOperatorNodeIPv6OnlyBeforeNameConflictP416(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "same-name", "one.example", "203.0.113.44", "203.0.113.45")

	body := []byte(`{
		"name":"same-name",
		"dialAddr":"2001:db8::1",
		"egressIp":"2001:db8::2",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeBadRequestNotCode(t, body, "name_taken")
}

func TestPostOperatorNodeIPv6OnlyBeforeDialCrossConflictP417(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNodeAddrs(t, pool, context.Background(), "existing-p417", "existing-p417.example",
		"203.0.113.70", "203.0.113.71", "2001:db8::70", "2001:db8::72")

	body := []byte(`{
		"name":"node-cross",
		"host":"cross.example",
		"dialAddr":"2001:db8::70",
		"egressIp":"2001:db8::71",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeBadRequestNotCode(t, body, "dial_addr_taken")
}

func TestPostOperatorNodeHostConflictP418(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-a", "same.example", "203.0.113.44", "203.0.113.45")

	body := []byte(`{
		"name":"node-b",
		"host":"same.example",
		"dialAddr":"203.0.113.45",
		"egressIp":"203.0.113.46",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "host_taken")
}

func TestPostOperatorNodeIPv6OnlyBeforeHostConflictP419(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-a", "same.example", "203.0.113.44", "203.0.113.45")

	body := []byte(`{
		"name":"node-b",
		"host":"same.example",
		"dialAddr":"2001:db8::3",
		"egressIp":"2001:db8::4",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeBadRequestNotCode(t, body, "host_taken")
}

func TestPostOperatorNodeHostCaseConflictP420(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-c", "same.example", "203.0.113.47", "203.0.113.48")

	body := []byte(`{
		"name":"node-d",
		"host":"Same.Example",
		"dialAddr":"203.0.113.49",
		"egressIp":"203.0.113.53",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "host_taken")
}

func TestPostOperatorNodeIPv6OnlyBeforeHostCaseConflictP421(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-case", "case.example", "203.0.113.91", "203.0.113.92")

	body := []byte(`{
		"name":"node-case-b",
		"host":"Case.Example",
		"dialAddr":"2001:db8::91",
		"egressIp":"2001:db8::92",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeBadRequestNotCode(t, body, "host_taken")
}

func TestPostOperatorNodeHostTrailingDotConflictP422(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-k", "node.example.com", "203.0.113.81", "203.0.113.82")

	body := []byte(`{
		"name":"node-m",
		"host":"node.example.com.",
		"dialAddr":"203.0.113.82",
		"egressIp":"203.0.113.83",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "host_taken")
}

func TestPostOperatorNodeIPv6OnlyBeforeHostTrailingDotConflictP423(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-dot", "node.example.com", "203.0.113.92", "203.0.113.93")

	body := []byte(`{
		"name":"node-dot-b",
		"host":"node.example.com.",
		"dialAddr":"2001:db8::93",
		"egressIp":"2001:db8::94",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeBadRequestNotCode(t, body, "host_taken")
}

func TestPostOperatorNodeHostWhitespaceConflictP424(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-n", "node.example.com", "203.0.113.84", "203.0.113.85")

	for _, host := range []string{" node.example.com", "node.example.com "} {
		body := []byte(`{
			"name":"node-p",
			"host":"` + host + `",
			"dialAddr":"203.0.113.85",
			"egressIp":"203.0.113.86",
			"region":"cn",
			"isp":""
		}`)
		assertPostOperatorNodeConflict(t, body, "host_taken")
	}
}

func TestPostOperatorNodeIPv6OnlyBeforeHostWhitespaceConflictP425(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-space", "space.example.com", "203.0.113.95", "203.0.113.96")

	for _, host := range []string{" space.example.com", "space.example.com "} {
		body := []byte(`{
			"name":"node-space-b",
			"host":"` + host + `",
			"dialAddr":"2001:db8::95",
			"egressIp":"2001:db8::96",
			"region":"cn",
			"isp":""
		}`)
		assertPostOperatorNodeBadRequestNotCode(t, body, "host_taken")
	}
}

func TestPostOperatorNodeDialAddrConflictP426(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-e", "e.example", "203.0.113.40", "203.0.113.41")

	body := []byte(`{
		"name":"node-f",
		"host":"f.example",
		"dialAddr":"203.0.113.40",
		"egressIp":"203.0.113.48",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "dial_addr_taken")
}

func TestPostOperatorNodeIPv6OnlyBeforeDialConflictP427(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNodeAddrs(t, pool, context.Background(), "node-e", "e.example",
		"2001:db8::7", "2001:db8::8", "203.0.113.77", "203.0.113.78")

	body := []byte(`{
		"name":"node-f",
		"host":"f.example",
		"dialAddr":"2001:db8::7",
		"egressIp":"2001:db8::8",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeBadRequestNotCode(t, body, "dial_addr_taken")
}

func TestPostOperatorNodeMappedDialAddrConflictP428(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-g", "g.example", "198.51.100.40", "198.51.100.41")

	body := []byte(`{
		"name":"node-h",
		"host":"h.example",
		"dialAddr":"::ffff:198.51.100.40",
		"egressIp":"198.51.100.41",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "dial_addr_taken")
}

func TestPostOperatorNodeNameBeforeHostConflictP429(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "same-name", "both.example", "203.0.113.51", "203.0.113.52")

	body := []byte(`{
		"name":"same-name",
		"host":"both.example",
		"dialAddr":"203.0.113.52",
		"egressIp":"203.0.113.54",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "name_taken")
}

func TestPostOperatorNodeHostBeforeDialConflictP430(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "node-i", "both2.example", "203.0.113.60", "203.0.113.61")

	body := []byte(`{
		"name":"node-j",
		"host":"both2.example",
		"dialAddr":"203.0.113.60",
		"egressIp":"203.0.113.61",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "host_taken")
}

func TestPostOperatorNodeNameBeforeDialConflictP431(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "same-name-2", "e2.example", "203.0.113.70", "203.0.113.71")

	body := []byte(`{
		"name":"same-name-2",
		"host":"f2.example",
		"dialAddr":"203.0.113.70",
		"egressIp":"203.0.113.71",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "name_taken")
}

func TestPostOperatorNodeNameBeforeSecondDialConflictP432(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "same-name", "existing.example", "203.0.113.80", "203.0.113.81")

	body := []byte(`{
		"name":"same-name",
		"host":"other.example",
		"dialAddr":"2001:db8::80",
		"egressIp":"2001:db8::81",
		"dialAddr6":"203.0.113.80",
		"egressIp6":"203.0.113.81",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "name_taken")
}

func TestPostOperatorNodeHostBeforeSecondDialConflictP433(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNodeAddrs(t, pool, context.Background(), "host-p433", "same.example",
		"2001:db8::90", "2001:db8::91", "203.0.113.90", "203.0.113.92")

	body := []byte(`{
		"name":"other-name",
		"host":"same.example",
		"dialAddr":"2001:db8::91",
		"egressIp":"2001:db8::92",
		"dialAddr6":"203.0.113.90",
		"egressIp6":"203.0.113.91",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "host_taken")
}

func TestPostOperatorNodeMappedDialAddr6HitsPrimaryDialP434(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNode(t, pool, context.Background(), "existing-p434", "existing-p434.example", "198.51.100.50", "198.51.100.51")

	body := []byte(`{
		"name":"node-p434",
		"host":"node-p434.example",
		"dialAddr":"2001:db8::50",
		"egressIp":"2001:db8::51",
		"dialAddr6":"::ffff:198.51.100.50",
		"egressIp6":"198.51.100.51",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "dial_addr_taken")
}

func TestPostOperatorNodeMappedDialAddr6HitsSecondDialP435(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNodeAddrs(t, pool, context.Background(), "existing-p435", "existing-p435.example",
		"2001:db8::66", "2001:db8::67", "198.51.100.66", "198.51.100.68")

	body := []byte(`{
		"name":"node-p435",
		"host":"node-p435.example",
		"dialAddr":"2001:db8::67",
		"egressIp":"2001:db8::68",
		"dialAddr6":"::ffff:198.51.100.66",
		"egressIp6":"198.51.100.67",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "dial_addr_taken")
}

func TestPostOperatorNodeMappedDialAddrHitsSecondDialP436(t *testing.T) {
	pool, _, _ := setupOperatorHTTPServerWithCA(t)
	insertTestAccessNodeAddrs(t, pool, context.Background(), "existing-p436", "existing-p436.example",
		"2001:db8::76", "2001:db8::77", "198.51.100.70", "2001:db8::78")

	body := []byte(`{
		"name":"node-p436",
		"host":"node-p436.example",
		"dialAddr":"::ffff:198.51.100.70",
		"egressIp":"198.51.100.71",
		"dialAddr6":"2001:db8::77",
		"egressIp6":"2001:db8::78",
		"region":"cn",
		"isp":""
	}`)
	assertPostOperatorNodeConflict(t, body, "dial_addr_taken")
}
