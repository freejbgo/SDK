package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type sessionRuleInfo struct {
	id       string
	nodePort int
}

func createSessionForwardRules(t *testing.T, srvURL, custToken, instanceID string, locals []int) []sessionRuleInfo {
	t.Helper()
	var rules []sessionRuleInfo
	for i, localPort := range locals {
		body, _ := json.Marshal(map[string]any{
			"name":       "r",
			"localPort":  localPort,
			"originHost": "origin-9f3c.example",
			"originPort": 7000 + i,
		})
		resp := postInstanceRule(t, srvURL, custToken, instanceID, body)
		if resp.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(resp.Body)
			t.Fatalf("rule %d status: %d body=%s", i, resp.StatusCode, raw)
		}
		var out struct {
			ID       string `json:"id"`
			NodePort int    `json:"nodePort"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatalf("decode: %v", err)
		}
		resp.Body.Close()
		rules = append(rules, sessionRuleInfo{id: strings.ToLower(out.ID), nodePort: out.NodePort})
	}
	return rules
}

func sessionNodeHeartbeatOnly(t *testing.T, srvURL, secret string, ports []int, spki string, gostOk bool) {
	t.Helper()
	hbBody, err := json.Marshal(map[string]any{
		"configEpoch":    1,
		"gostOk":         gostOk,
		"listeningPorts": ports,
		"spkiSha256":     spki,
	})
	if err != nil {
		t.Fatalf("marshal heartbeat: %v", err)
	}
	hbResp := postNodeHeartbeat(t, srvURL, secret, "application/json", hbBody, true)
	hbResp.Body.Close()
	if hbResp.StatusCode != http.StatusOK {
		t.Fatalf("heartbeat status: %d", hbResp.StatusCode)
	}
}

func syncNodeHeartbeatsNow(t *testing.T, pool *pgxpool.Pool, ctx context.Context, ids ...uuid.UUID) {
	t.Helper()
	for _, id := range ids {
		if _, err := pool.Exec(ctx, `UPDATE access_nodes SET last_heartbeat_at = now() WHERE id = $1`, id); err != nil {
			t.Fatalf("sync heartbeat %s: %v", id, err)
		}
	}
}

func TestSessionLargerIntersectionBeatsHeartbeatP589(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	enableRegistration(t, pool, context.Background())
	custToken := registerCustomer(t, srvURL, "session-p589@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	rules := createSessionForwardRules(t, srvURL, custToken, instanceID, []int{testLocalRulePort0, testLocalRulePort1, testLocalRulePort2, testLocalRulePort3})

	respA := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p589-a",
		"host":"node-p589-a.example",
		"dialAddrs":["203.0.113.40"],
		"egressIps":["203.0.113.41"],
		"region":"cn",
		"isp":""
	}`))
	var nodeA struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respA.Body).Decode(&nodeA)
	respA.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeA.ID, nodeA.Secret,
		[]int{rules[0].nodePort, rules[1].nodePort, rules[2].nodePort}, strings.Repeat("a", 64))

	respB := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p589-b",
		"host":"node-p589-b.example",
		"dialAddrs":["203.0.113.50"],
		"egressIps":["203.0.113.51"],
		"region":"cn",
		"isp":""
	}`))
	var nodeB struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respB.Body).Decode(&nodeB)
	respB.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeB.ID, nodeB.Secret,
		[]int{rules[2].nodePort, rules[3].nodePort}, strings.Repeat("b", 64))

	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
		AccessPoints []struct {
			Host string `json:"host"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	wantRuleIDs := []string{rules[0].id, rules[1].id, rules[2].id}
	if len(out.Rules) != 3 {
		t.Fatalf("rules: %s", raw)
	}
	for i, want := range wantRuleIDs {
		if out.Rules[i].ID != want {
			t.Fatalf("rule[%d]: %q want %q body=%s", i, out.Rules[i].ID, want, raw)
		}
	}
	if len(out.AccessPoints) != 1 || out.AccessPoints[0].Host != "node-p589-a.example" {
		t.Fatalf("accessPoints: %s", raw)
	}
}

func TestSessionSameHeartbeatPicksLowerNodeIDP590(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p590@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	rules := createSessionForwardRules(t, srvURL, custToken, instanceID, []int{testLocalRulePort0, testLocalRulePort1, testLocalRulePort2})

	respA := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p590-a",
		"host":"node-p590-a.example",
		"dialAddrs":["203.0.113.40"],
		"egressIps":["203.0.113.41"],
		"region":"cn",
		"isp":""
	}`))
	var nodeA struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respA.Body).Decode(&nodeA)
	respA.Body.Close()

	respB := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p590-b",
		"host":"node-p590-b.example",
		"dialAddrs":["203.0.113.50"],
		"egressIps":["203.0.113.51"],
		"region":"cn",
		"isp":""
	}`))
	var nodeB struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respB.Body).Decode(&nodeB)
	respB.Body.Close()

	idA := uuid.MustParse(nodeA.ID)
	idB := uuid.MustParse(nodeB.ID)
	lowerIsA := strings.ToLower(idA.String()) < strings.ToLower(idB.String())

	var lowerHost string
	if lowerIsA {
		lowerHost = "node-p590-a.example"
		sessionNodeHeartbeatOnly(t, srvURL, nodeA.Secret,
			[]int{rules[0].nodePort, rules[1].nodePort}, strings.Repeat("a", 64), true)
		sessionNodeHeartbeatOnly(t, srvURL, nodeB.Secret,
			[]int{rules[1].nodePort, rules[2].nodePort}, strings.Repeat("b", 64), true)
	} else {
		lowerHost = "node-p590-b.example"
		sessionNodeHeartbeatOnly(t, srvURL, nodeB.Secret,
			[]int{rules[0].nodePort, rules[1].nodePort}, strings.Repeat("b", 64), true)
		sessionNodeHeartbeatOnly(t, srvURL, nodeA.Secret,
			[]int{rules[1].nodePort, rules[2].nodePort}, strings.Repeat("a", 64), true)
	}
	trustResp := postOperatorNodeTrust(t, srvURL, opToken, nodeA.ID)
	trustResp.Body.Close()
	trustResp = postOperatorNodeTrust(t, srvURL, opToken, nodeB.ID)
	trustResp.Body.Close()
	syncNodeHeartbeatsNow(t, pool, ctx, idA, idB)

	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
		AccessPoints []struct {
			Host string `json:"host"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	wantRuleIDs := []string{rules[0].id, rules[1].id}
	if len(out.Rules) != 2 {
		t.Fatalf("rules: %s", raw)
	}
	for i, want := range wantRuleIDs {
		if out.Rules[i].ID != want {
			t.Fatalf("rule[%d]: %q want %q", i, out.Rules[i].ID, want)
		}
	}
	if len(out.AccessPoints) != 1 || out.AccessPoints[0].Host != lowerHost {
		t.Fatalf("accessPoints want %q got %s body=%s", lowerHost, raw, raw)
	}
}

func TestUntrustedHidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	enableRegistration(t, pool, context.Background())
	custToken := registerCustomer(t, srvURL, "session-p591@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	rules := createSessionForwardRules(t, srvURL, custToken, instanceID, []int{testLocalRulePort0})

	respTrusted := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p591-trusted",
		"host":"node-p591-trusted.example",
		"dialAddrs":["203.0.113.60"],
		"egressIps":["203.0.113.61"],
		"region":"cn",
		"isp":""
	}`))
	var trusted struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respTrusted.Body).Decode(&trusted)
	respTrusted.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, trusted.ID, trusted.Secret,
		[]int{rules[0].nodePort}, strings.Repeat("t", 64))

	respHidden := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p591-untrusted",
		"host":"node-p591-untrusted.example",
		"dialAddrs":["203.0.113.70"],
		"egressIps":["203.0.113.71"],
		"region":"cn",
		"isp":""
	}`))
	var hidden struct {
		Secret string `json:"secret"`
	}
	json.NewDecoder(respHidden.Body).Decode(&hidden)
	respHidden.Body.Close()
	sessionNodeHeartbeatOnly(t, srvURL, hidden.Secret, []int{rules[0].nodePort}, strings.Repeat("u", 64), true)

	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		AccessPoints []struct {
			Host string `json:"host"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, ap := range out.AccessPoints {
		if ap.Host == "node-p591-untrusted.example" {
			t.Fatalf("untrusted in accessPoints: %s", raw)
		}
	}
	if len(out.AccessPoints) != 1 || out.AccessPoints[0].Host != "node-p591-trusted.example" {
		t.Fatalf("accessPoints: %s", raw)
	}
}

func TestGostNotOKHiddenP592(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p592@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	rules := createSessionForwardRules(t, srvURL, custToken, instanceID, []int{testLocalRulePort0})

	respOK := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p592-ok",
		"host":"node-p592-ok.example",
		"dialAddrs":["203.0.113.80"],
		"egressIps":["203.0.113.81"],
		"region":"cn",
		"isp":""
	}`))
	var okNode struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respOK.Body).Decode(&okNode)
	respOK.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, okNode.ID, okNode.Secret,
		[]int{rules[0].nodePort}, strings.Repeat("o", 64))

	respBad := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p592-bad",
		"host":"node-p592-bad.example",
		"dialAddrs":["203.0.113.90"],
		"egressIps":["203.0.113.91"],
		"region":"cn",
		"isp":""
	}`))
	var badNode struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respBad.Body).Decode(&badNode)
	respBad.Body.Close()
	sessionNodeHeartbeatOnly(t, srvURL, badNode.Secret, []int{rules[0].nodePort}, strings.Repeat("x", 64), false)
	trustResp := postOperatorNodeTrust(t, srvURL, opToken, badNode.ID)
	trustResp.Body.Close()
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET gost_ok = false WHERE id = $1`, uuid.MustParse(badNode.ID)); err != nil {
		t.Fatalf("gost_ok: %v", err)
	}

	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		AccessPoints []struct {
			Host string `json:"host"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, ap := range out.AccessPoints {
		if ap.Host == "node-p592-bad.example" {
			t.Fatalf("gost_ok false in accessPoints: %s", raw)
		}
	}
}

func TestSessionAccessPointsNewerHeartbeatFirstP593(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	enableRegistration(t, pool, context.Background())
	custToken := registerCustomer(t, srvURL, "session-p593@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	rules := createSessionForwardRules(t, srvURL, custToken, instanceID, []int{testLocalRulePort0, testLocalRulePort1})
	allPorts := []int{rules[0].nodePort, rules[1].nodePort}

	respA := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p593-a",
		"host":"node-p593-a.example",
		"dialAddrs":["203.0.113.40"],
		"egressIps":["203.0.113.41"],
		"region":"cn",
		"isp":""
	}`))
	var nodeA struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respA.Body).Decode(&nodeA)
	respA.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeA.ID, nodeA.Secret, allPorts, strings.Repeat("a", 64))

	respB := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p593-b",
		"host":"node-p593-b.example",
		"dialAddrs":["203.0.113.50"],
		"egressIps":["203.0.113.51"],
		"region":"cn",
		"isp":""
	}`))
	var nodeB struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respB.Body).Decode(&nodeB)
	respB.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeB.ID, nodeB.Secret, allPorts, strings.Repeat("b", 64))

	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		AccessPoints []struct {
			Host string `json:"host"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.AccessPoints) < 2 {
		t.Fatalf("accessPoints: %s", raw)
	}
	if out.AccessPoints[0].Host != "node-p593-b.example" {
		t.Fatalf("first host: %q body=%s", out.AccessPoints[0].Host, raw)
	}
}

func TestSessionAccessPointsLowerIDFirstP594(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p594@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	rules := createSessionForwardRules(t, srvURL, custToken, instanceID, []int{testLocalRulePort0, testLocalRulePort1})
	allPorts := []int{rules[0].nodePort, rules[1].nodePort}

	respA := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p594-a",
		"host":"node-p594-a.example",
		"dialAddrs":["203.0.113.40"],
		"egressIps":["203.0.113.41"],
		"region":"cn",
		"isp":""
	}`))
	var nodeA struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respA.Body).Decode(&nodeA)
	respA.Body.Close()

	respB := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p594-b",
		"host":"node-p594-b.example",
		"dialAddrs":["203.0.113.50"],
		"egressIps":["203.0.113.51"],
		"region":"cn",
		"isp":""
	}`))
	var nodeB struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respB.Body).Decode(&nodeB)
	respB.Body.Close()

	idA := uuid.MustParse(nodeA.ID)
	idB := uuid.MustParse(nodeB.ID)
	lowerHost := "node-p594-a.example"
	higherHost := "node-p594-b.example"
	if strings.ToLower(idB.String()) < strings.ToLower(idA.String()) {
		lowerHost, higherHost = higherHost, lowerHost
	}

	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeA.ID, nodeA.Secret, allPorts, strings.Repeat("a", 64))
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeB.ID, nodeB.Secret, allPorts, strings.Repeat("b", 64))
	syncNodeHeartbeatsNow(t, pool, ctx, idA, idB)

	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		AccessPoints []struct {
			Host string `json:"host"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.AccessPoints) < 2 {
		t.Fatalf("accessPoints: %s", raw)
	}
	if out.AccessPoints[0].Host != lowerHost {
		t.Fatalf("first host: %q want %q body=%s", out.AccessPoints[0].Host, lowerHost, raw)
	}
	_ = higherHost
}

func TestSessionRulesOrderedByCreatedAtP595(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p595@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)
	instUUID := uuid.MustParse(instanceID)

	firstID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	secondID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	t1 := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Second)
	insertTestInstanceRule(t, pool, ctx, instUUID, firstID, testLocalRulePort1, testNodePortA, t1)
	insertTestInstanceRule(t, pool, ctx, instUUID, secondID, testLocalRulePort2, testNodePortB, t2)

	respNode := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p595",
		"host":"node-p595.example",
		"dialAddrs":["203.0.113.40"],
		"egressIps":["203.0.113.41"],
		"region":"cn",
		"isp":""
	}`))
	var nodeOut struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respNode.Body).Decode(&nodeOut)
	respNode.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeOut.ID, nodeOut.Secret, []int{testNodePortA, testNodePortB}, strings.Repeat("e", 64))

	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Rules) != 2 {
		t.Fatalf("rules: %s", raw)
	}
	wantFirst := strings.ToLower(firstID.String())
	if out.Rules[0].ID != wantFirst {
		t.Fatalf("rule[0]: %q want %q", out.Rules[0].ID, wantFirst)
	}
}

func TestSessionRulesTieBreakIDP596(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p596@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)
	instUUID := uuid.MustParse(instanceID)

	same := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	largerID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	smallerID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	insertTestInstanceRule(t, pool, ctx, instUUID, largerID, testLocalRulePort3, testNodePortC, same)
	insertTestInstanceRule(t, pool, ctx, instUUID, smallerID, testLocalRulePort4, testNodePortD, same)

	respNode := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p596",
		"host":"node-p596.example",
		"dialAddrs":["203.0.113.40"],
		"egressIps":["203.0.113.41"],
		"region":"cn",
		"isp":""
	}`))
	var nodeOut struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respNode.Body).Decode(&nodeOut)
	respNode.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeOut.ID, nodeOut.Secret, []int{testNodePortC, testNodePortD}, strings.Repeat("f", 64))

	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Rules) != 2 {
		t.Fatalf("rules: %s", raw)
	}
	wantFirst := strings.ToLower(smallerID.String())
	if out.Rules[0].ID != wantFirst {
		t.Fatalf("rule[0]: %q want %q", out.Rules[0].ID, wantFirst)
	}
}

func TestNodeDropsAfter90s(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p597@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	rules := createSessionForwardRules(t, srvURL, custToken, instanceID, []int{testLocalRulePort0})

	respNode := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p597",
		"host":"node-p597.example",
		"dialAddrs":["203.0.113.40"],
		"egressIps":["203.0.113.41"],
		"region":"cn",
		"isp":""
	}`))
	var nodeOut struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respNode.Body).Decode(&nodeOut)
	respNode.Body.Close()
	nodeID := uuid.MustParse(nodeOut.ID)

	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeOut.ID, nodeOut.Secret,
		[]int{rules[0].nodePort}, strings.Repeat("n", 64))

	before := sessionCount(t, pool, ctx)
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET last_heartbeat_at = NULL WHERE id = $1`, nodeID); err != nil {
		t.Fatalf("null hb: %v", err)
	}
	resp, raw := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	assertSessionBootstrapCode0TwoPlaces(t, pool, ctx, resp, raw, before)

	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeOut.ID, nodeOut.Secret,
		[]int{rules[0].nodePort}, strings.Repeat("n", 64))
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET last_heartbeat_at = now() - interval '90 seconds' WHERE id = $1`, nodeID); err != nil {
		t.Fatalf("90s hb: %v", err)
	}
	postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	after150 := sessionCount(t, pool, ctx)

	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET last_heartbeat_at = now() - interval '90 seconds' - interval '1 millisecond' WHERE id = $1`, nodeID); err != nil {
		t.Fatalf("stale hb: %v", err)
	}
	resp, raw = postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	assertSessionBootstrapCode0TwoPlaces(t, pool, ctx, resp, raw, after150)
}

func TestSessionEmptyListenPortsReturnsCode0P598(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p598@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	createSessionForwardRules(t, srvURL, custToken, instanceID, []int{testLocalRulePort0})

	respNode := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p598",
		"host":"node-p598.example",
		"dialAddrs":["203.0.113.40"],
		"egressIps":["203.0.113.41"],
		"region":"cn",
		"isp":""
	}`))
	var nodeOut struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respNode.Body).Decode(&nodeOut)
	respNode.Body.Close()
	nodeID := uuid.MustParse(nodeOut.ID)

	sessionNodeHeartbeatOnly(t, srvURL, nodeOut.Secret, []int{}, strings.Repeat("z", 64), true)
	trustResp := postOperatorNodeTrust(t, srvURL, opToken, nodeOut.ID)
	trustResp.Body.Close()
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET listen_ports = '{}' WHERE id = $1`, nodeID); err != nil {
		t.Fatalf("listen_ports: %v", err)
	}

	before := sessionCount(t, pool, ctx)
	resp, raw := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	assertSessionBootstrapCode0TwoPlaces(t, pool, ctx, resp, raw, before)
}
