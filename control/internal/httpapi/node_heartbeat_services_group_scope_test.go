package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

func TestNodeHeartbeatDedicatedNodeSkipsPublicPoolRules(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-scope@example.com")

	groupID := postOperatorNodeGroup(t, srvURL, opToken, "scope-vip")

	respPub := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"scope-public",
		"host":"scope-public.example",
		"dialAddrs":["203.0.113.80"],
		"egressIps":["203.0.113.81"],
		"region":"cn",
		"isp":""
	}`))
	var pub struct {
		Secret string `json:"secret"`
	}
	if err := json.NewDecoder(respPub.Body).Decode(&pub); err != nil {
		t.Fatalf("decode pub: %v", err)
	}
	respPub.Body.Close()

	dedicatedBody, _ := json.Marshal(map[string]any{
		"name":        "scope-vip-node",
		"host":        "scope-vip.example",
		"dialAddrs":   []string{"203.0.113.90"},
		"egressIps":   []string{"203.0.113.91"},
		"region":      "cn",
		"isp":         "",
		"nodeGroupId": groupID,
	})
	respDed := postOperatorNode(t, srvURL, opToken, dedicatedBody)
	var ded struct {
		Secret string `json:"secret"`
	}
	if err := json.NewDecoder(respDed.Body).Decode(&ded); err != nil {
		t.Fatalf("decode ded: %v", err)
	}
	respDed.Body.Close()

	instanceID := createCustomerInstanceID(t, srvURL, custToken, "inst-scope")
	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(
		`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`,
		testLocalRulePort0,
	)))
	respRule.Body.Close()
	if respRule.StatusCode != 200 {
		t.Fatalf("rule status: %d", respRule.StatusCode)
	}

	pubServices := decodeHeartbeatServices(t, heartbeatResponseRaw(t, srvURL, pub.Secret))
	if len(pubServices) != 1 {
		t.Fatalf("public node services: %+v", pubServices)
	}
	dedServices := decodeHeartbeatServices(t, heartbeatResponseRaw(t, srvURL, ded.Secret))
	if len(dedServices) != 0 {
		t.Fatalf("dedicated node got public-pool rules: %+v", dedServices)
	}
}