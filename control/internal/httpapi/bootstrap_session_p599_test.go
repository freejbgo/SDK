package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func session150ClientIP(t *testing.T, srvURL, instanceID, keyPlain string, edit func(*http.Request)) string {
	t.Helper()
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, edit)
	var out struct {
		ClientIP string `json:"clientIp"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	return out.ClientIP
}

func TestSessionListenPortFilterP599(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p599@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)
	instUUID := uuid.MustParse(instanceID)

	ruleID := uuid.MustParse("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	insertTestInstanceRule(t, pool, ctx, instUUID, ruleID, testLocalRulePort1, testNodePortA, time.Now())

	respNode := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p599",
		"host":"node-p599.example",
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
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeOut.ID, nodeOut.Secret, []int{testNodePortA}, strings.Repeat("n", 64))
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET listen_ports = $1 WHERE id = $2`, []int{testWellKnownHTTPPort, testNodePortA}, uuid.MustParse(nodeOut.ID)); err != nil {
		t.Fatalf("listen_ports: %v", err)
	}

	before := sessionCount(t, pool, ctx)
	resp, raw := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp, raw, before)

	var out struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	wantID := strings.ToLower(ruleID.String())
	if len(out.Rules) != 1 || out.Rules[0].ID != wantID {
		t.Fatalf("rules: %s", raw)
	}
}

func TestSessionIntersectionCountsValidPortsP600(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p600@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)
	instUUID := uuid.MustParse(instanceID)

	rule1 := uuid.MustParse("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	rule2 := uuid.MustParse("cccccccc-cccc-4ccc-8ccc-cccccccccccc")
	t0 := time.Now()
	insertTestInstanceRule(t, pool, ctx, instUUID, rule1, testLocalRulePort1, testNodePortA, t0)
	insertTestInstanceRule(t, pool, ctx, instUUID, rule2, testLocalRulePort2, testNodePortB, t0.Add(time.Second))

	respA := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p600-a",
		"host":"node-p600-a.example",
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
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeA.ID, nodeA.Secret, []int{testNodePortA}, strings.Repeat("a", 64))
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET listen_ports = $1 WHERE id = $2`, []int{testNodePortA, testWellKnownHTTPPort}, uuid.MustParse(nodeA.ID)); err != nil {
		t.Fatalf("listen_ports A: %v", err)
	}

	respB := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p600-b",
		"host":"node-p600-b.example",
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
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeB.ID, nodeB.Secret, []int{testNodePortA, testNodePortB}, strings.Repeat("b", 64))
	if _, err := pool.Exec(ctx, `UPDATE access_nodes SET listen_ports = $1 WHERE id = $2`, []int{testNodePortA, testNodePortB}, uuid.MustParse(nodeB.ID)); err != nil {
		t.Fatalf("listen_ports B: %v", err)
	}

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
		t.Fatalf("decode: %v", err)
	}
	wantRules := []string{strings.ToLower(rule1.String()), strings.ToLower(rule2.String())}
	if len(out.Rules) != 2 {
		t.Fatalf("rules: %s", raw)
	}
	for i, want := range wantRules {
		if out.Rules[i].ID != want {
			t.Fatalf("rule[%d]: %q want %q", i, out.Rules[i].ID, want)
		}
	}
	if len(out.AccessPoints) != 1 || out.AccessPoints[0].Host != "node-p600-b.example" {
		t.Fatalf("accessPoints: %s", raw)
	}
}

func TestSessionClientIPXFFLeftmostP601(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ip := session150ClientIP(t, srvURL, instanceID, keyPlain, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "203.0.113.11, 203.0.113.12")
		req.Header.Set("X-Real-IP", "203.0.113.99")
	})
	if ip != "203.0.113.11" {
		t.Fatalf("clientIp: %q", ip)
	}
}

func TestSessionClientIPTrustedProxyIPv6P602(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "2001:db8::1")
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ip := session150ClientIP(t, srvURL, instanceID, keyPlain, func(req *http.Request) {
		req.RemoteAddr = "[2001:db8::1]:12345"
		req.Header.Set("X-Forwarded-For", "203.0.113.8")
	})
	if ip != "203.0.113.8" {
		t.Fatalf("clientIp: %q", ip)
	}
}

func TestSessionClientIPTrustedProxyUnmapP603(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "::ffff:127.0.0.1")
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ip := session150ClientIP(t, srvURL, instanceID, keyPlain, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "203.0.113.9")
	})
	if ip != "203.0.113.9" {
		t.Fatalf("clientIp: %q", ip)
	}
}

func TestSessionClientIPUntrustedSourcesP604(t *testing.T) {
	t.Run("peerNotListed", func(t *testing.T) {
		t.Setenv("TRUSTED_PROXIES", "203.0.113.254")
		_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
		ip := session150ClientIP(t, srvURL, instanceID, keyPlain, func(req *http.Request) {
			req.Header.Set("X-Forwarded-For", "203.0.113.5")
		})
		if ip != "127.0.0.1" {
			t.Fatalf("clientIp: %q", ip)
		}
	})
	t.Run("invalidLeftSegment", func(t *testing.T) {
		_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
		ip := session150ClientIP(t, srvURL, instanceID, keyPlain, func(req *http.Request) {
			req.Header.Set("X-Forwarded-For", "not-an-ip, 203.0.113.6")
		})
		if ip != "127.0.0.1" {
			t.Fatalf("clientIp: %q", ip)
		}
	})
	t.Run("emptyTrustedList", func(t *testing.T) {
		t.Setenv("TRUSTED_PROXIES", "")
		_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
		ip := session150ClientIP(t, srvURL, instanceID, keyPlain, func(req *http.Request) {
			req.Header.Set("X-Forwarded-For", "203.0.113.7")
		})
		if ip != "127.0.0.1" {
			t.Fatalf("clientIp: %q", ip)
		}
	})
}

func TestSessionClientIPBracketXFFUsesPeerP605(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ip := session150ClientIP(t, srvURL, instanceID, keyPlain, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "[2001:db8::8]")
	})
	if ip != "127.0.0.1" {
		t.Fatalf("clientIp: %q want TCP peer", ip)
	}
	if strings.Contains(ip, "[") {
		t.Fatalf("clientIp brackets: %q", ip)
	}
}
