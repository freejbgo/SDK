package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func sessionBody(instanceID, keyPlain, platform, sdkVersion string) []byte {
	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   platform,
		"sdkVersion": sdkVersion,
	})
	return body
}

func TestSessionPlatformAndroidP562(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	resp, raw := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "android", "0.1.0"))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPlatformIOSP563(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	resp, raw := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "ios", "0.1.0"))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPlatformLinuxRejectedP564(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	resp, raw := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "linux", "0.1.0"))
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionJSONCharsetUTF8P565(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	resp, raw := postSessionContentType(t, srvURL, "application/json; charset=utf-8", body)
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionEarlierKeyP566(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p566@example.com")

	nodeID, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p566", "node-p566.example")
	instanceID, earlierKey := createInstanceWithKey(t, srvURL, custToken)
	laterResp := postInstanceKeys(t, srvURL, custToken, instanceID)
	laterResp.Body.Close()
	if laterResp.StatusCode != http.StatusOK {
		t.Fatalf("later key status: %d", laterResp.StatusCode)
	}

	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"origin-9f3c.example","originPort":7000}`, testLocalRulePort0)))
	defer respRule.Body.Close()
	if respRule.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(respRule.Body)
		t.Fatalf("rule status: %d body=%s", respRule.StatusCode, raw)
	}
	var ruleOut struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(respRule.Body).Decode(&ruleOut); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	spki := strings.Repeat("e", 64)
	hbBody, err := json.Marshal(map[string]any{
		"configEpoch":    1,
		"gostOk":         true,
		"listeningPorts": []int{ruleOut.NodePort},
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
	trustResp := postOperatorNodeTrust(t, srvURL, opToken, nodeID)
	trustResp.Body.Close()
	if trustResp.StatusCode != http.StatusNoContent {
		t.Fatalf("trust status: %d", trustResp.StatusCode)
	}

	before := sessionCount(t, pool, ctx)
	resp, raw := postSession(t, srvURL, sessionBody(instanceID, earlierKey, "windows", "0.1.0"))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionSDKVersion32RunesP567(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	sdk := strings.Repeat("测", 32)
	resp, raw := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", sdk))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp, raw, before)
}
