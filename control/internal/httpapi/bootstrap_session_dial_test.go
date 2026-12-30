package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func postSession150DialAddrs(t *testing.T, srvURL, instanceID, keyPlain string, edit func(*http.Request)) []string {
	t.Helper()
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	resp, raw := postSessionWithRequest(t, srvURL, body, edit)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	return decodeSession150DialAddrs(t, raw)
}

func TestSessionAccessPointDialAfterPatch(t *testing.T) {
	_, srvURL, opToken, nodeID, instanceID, keyPlain := setupSessionBootstrap150WithNodeBody(t, []byte(`{
		"name":"node-patch-dial",
		"host":"node-patch-dial.example",
		"dialAddrs":["203.0.113.77"],
		"egressIps":["203.0.113.78"],
		"region":"cn",
		"isp":""
	}`))
	addrs := postSession150DialAddrs(t, srvURL, instanceID, keyPlain, nil)
	if len(addrs) == 0 || addrs[0] != "203.0.113.77" {
		t.Fatalf("before patch dialAddrs: %v", addrs)
	}
	patchBody := []byte(`{
		"name":"node-patch-dial",
		"dialAddrs":["203.0.113.88"],
		"egressIps":["203.0.113.89"],
		"region":"cn",
		"isp":""
	}`)
	patchResp := patchOperatorNode(t, srvURL, opToken, nodeID, patchBody)
	patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusNoContent {
		t.Fatalf("patch status: %d", patchResp.StatusCode)
	}
	addrs = postSession150DialAddrs(t, srvURL, instanceID, keyPlain, nil)
	if len(addrs) == 0 || addrs[0] != "203.0.113.88" {
		t.Fatalf("after patch dialAddrs: %v", addrs)
	}
}

func TestSessionAccessPointRegionAfterPatch(t *testing.T) {
	_, srvURL, opToken, nodeID, instanceID, keyPlain := setupSessionBootstrap150WithNodeBody(t, []byte(`{
		"name":"node-patch-region",
		"host":"node-patch-region.example",
		"dialAddrs":["203.0.113.79"],
		"egressIps":["203.0.113.80"],
		"region":"cn-east",
		"isp":""
	}`))
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var before struct {
		Code         int `json:"code"`
		AccessPoints []struct {
			Region string `json:"region"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &before); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if before.Code != 150 || len(before.AccessPoints) == 0 || before.AccessPoints[0].Region != "cn-east" {
		t.Fatalf("before region: %s", raw)
	}
	patchBody := []byte(`{
		"name":"node-patch-region",
		"dialAddrs":["203.0.113.79"],
		"egressIps":["203.0.113.80"],
		"region":"cn-north",
		"isp":""
	}`)
	patchResp := patchOperatorNode(t, srvURL, opToken, nodeID, patchBody)
	patchResp.Body.Close()
	if patchResp.StatusCode != http.StatusNoContent {
		t.Fatalf("patch status: %d", patchResp.StatusCode)
	}
	resp2, raw2 := postSession(t, srvURL, body)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status2: %d body=%s", resp2.StatusCode, raw2)
	}
	var after struct {
		Code         int `json:"code"`
		AccessPoints []struct {
			Region string `json:"region"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw2, &after); err != nil {
		t.Fatalf("decode2: %v", err)
	}
	if after.Code != 150 || len(after.AccessPoints) == 0 || after.AccessPoints[0].Region != "cn-north" {
		t.Fatalf("after region: %s", raw2)
	}
}

func TestSessionAccessPointDialAddrP568(t *testing.T) {
	_, srvURL, _, _, instanceID, keyPlain := setupSessionBootstrap150WithNodeBody(t, []byte(`{
		"name":"node-p568",
		"host":"node-p568.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"region":"cn",
		"isp":""
	}`))
	addrs := postSession150DialAddrs(t, srvURL, instanceID, keyPlain, nil)
	if len(addrs) == 0 || addrs[0] != "203.0.113.10" {
		t.Fatalf("dialAddrs: %v", addrs)
	}
}

func TestSessionAccessPointDialAddrIPv6P569(t *testing.T) {
	_, srvURL, _, _, instanceID, keyPlain := setupSessionBootstrap150WithNodeBody(t, []byte(`{
		"name":"node-p569",
		"host":"node-p569.example",
		"dialAddrs":["203.0.113.20"],
		"egressIps":["203.0.113.21"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["2001:db8::2"],
		"region":"cn",
		"isp":""
	}`))
	addrs := postSession150DialAddrs(t, srvURL, instanceID, keyPlain, nil)
	if len(addrs) < 2 || addrs[1] != "2001:db8::1" {
		t.Fatalf("dialAddrs: %v", addrs)
	}
}

func TestSessionSingleAccessPointP570(t *testing.T) {
	_, srvURL, _, _, instanceID, keyPlain := setupSessionBootstrap150WithNodeBody(t, []byte(`{
		"name":"node-p570",
		"host":"node-p570.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"region":"cn",
		"isp":""
	}`))
	addrs := postSession150DialAddrs(t, srvURL, instanceID, keyPlain, nil)
	if len(addrs) != 1 {
		t.Fatalf("dialAddrs: %v", addrs)
	}
	if addrs[0] != "203.0.113.10" {
		t.Fatalf("dialAddr: %q", addrs[0])
	}
}

func TestSessionDualAccessPointP571(t *testing.T) {
	_, srvURL, _, _, instanceID, keyPlain := setupSessionBootstrap150WithNodeBody(t, []byte(`{
		"name":"node-p571",
		"host":"node-p571.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["203.0.113.21"],
		"region":"hk",
		"isp":""
	}`))
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		Code         int `json:"code"`
		AccessPoints []struct {
			Host       string `json:"host"`
			DialAddr   string `json:"dialAddr"`
			Region     string `json:"region"`
			SpkiSha256 string `json:"spkiSha256"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Code != 150 || len(out.AccessPoints) != 2 {
		t.Fatalf("accessPoints: %s", raw)
	}
	a, b := out.AccessPoints[0], out.AccessPoints[1]
	if a.DialAddr != "203.0.113.10" || b.DialAddr != "2001:db8::1" {
		t.Fatalf("dialAddrs: %+v", out.AccessPoints)
	}
	if a.Host != b.Host || a.Region != b.Region || a.SpkiSha256 != b.SpkiSha256 {
		t.Fatalf("host/region/spki differ: %+v", out.AccessPoints)
	}
}

func TestSessionSecondAccessPointIPv4P572(t *testing.T) {
	_, srvURL, _, _, instanceID, keyPlain := setupSessionBootstrap150WithNodeBody(t, []byte(`{
		"name":"node-p572",
		"host":"node-p572.example",
		"dialAddrs":["203.0.113.20"],
		"egressIps":["203.0.113.21"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["2001:db8::2"],
		"region":"cn",
		"isp":""
	}`))
	addrs := postSession150DialAddrs(t, srvURL, instanceID, keyPlain, nil)
	if len(addrs) < 2 || addrs[0] != "203.0.113.20" || addrs[1] != "2001:db8::1" {
		t.Fatalf("dialAddrs: %v", addrs)
	}
}

func TestSessionAccessPointOrderP573(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	enableRegistration(t, pool, context.Background())
	custToken := registerCustomer(t, srvURL, "session-p573@example.com")

	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)
	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"origin-9f3c.example","originPort":7000}`, testLocalRulePort0)))
	defer respRule.Body.Close()
	if respRule.StatusCode != http.StatusOK {
		t.Fatalf("rule status: %d", respRule.StatusCode)
	}
	var ruleOut struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(respRule.Body).Decode(&ruleOut); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	respB := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p573-old",
		"host":"node-p573-old.example",
		"dialAddrs":["203.0.113.30"],
		"egressIps":["203.0.113.31"],
		"region":"cn",
		"isp":""
	}`))
	var nodeB struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respB.Body).Decode(&nodeB)
	respB.Body.Close()
	sessionHeartbeatAndTrust(t, srvURL, opToken, nodeB.ID, nodeB.Secret, ruleOut.NodePort, strings.Repeat("1", 64))

	respA := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p573-new",
		"host":"node-p573-new.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["203.0.113.12"],
		"region":"cn",
		"isp":""
	}`))
	var nodeA struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respA.Body).Decode(&nodeA)
	respA.Body.Close()
	sessionHeartbeatAndTrust(t, srvURL, opToken, nodeA.ID, nodeA.Secret, ruleOut.NodePort, strings.Repeat("2", 64))

	addrs := postSession150DialAddrs(t, srvURL, instanceID, keyPlain, nil)
	want := []string{"203.0.113.10", "2001:db8::1", "203.0.113.30"}
	if len(addrs) != len(want) {
		t.Fatalf("dialAddrs: %v want %v", addrs, want)
	}
	for i := range want {
		if addrs[i] != want[i] {
			t.Fatalf("dialAddrs: %v want %v", addrs, want)
		}
	}
}

func TestSessionClientIPP574(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		Code     int    `json:"code"`
		ClientIP string `json:"clientIp"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Code != 150 {
		t.Fatalf("code: %d", out.Code)
	}
	if out.ClientIP != "127.0.0.1" {
		t.Fatalf("clientIp: %q", out.ClientIP)
	}
	if strings.Contains(out.ClientIP, "[") || strings.Contains(out.ClientIP, "]") {
		t.Fatalf("clientIp brackets: %q", out.ClientIP)
	}
}

func TestSessionClientIPMappedXFFP575(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	resp, raw := postSessionWithRequest(t, srvURL, body, func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "::ffff:203.0.113.8")
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		Code     int    `json:"code"`
		ClientIP string `json:"clientIp"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.ClientIP != "203.0.113.8" {
		t.Fatalf("clientIp: %q body=%s", out.ClientIP, raw)
	}
}
