package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func postOperatorNodeGroup(t *testing.T, srvURL, opToken, name string) string {
	body, _ := json.Marshal(map[string]string{"name": name})
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/operator/node-groups", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+opToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post group: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("post group: %d", resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out.ID
}

func sessionAccessPointHosts(t *testing.T, srvURL, instanceID, keyPlain string) []string {
	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		AccessPoints []struct {
			Host string `json:"host"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	hosts := make([]string, 0, len(out.AccessPoints))
	for _, ap := range out.AccessPoints {
		hosts = append(hosts, ap.Host)
	}
	return hosts
}

func hostsContain(hosts []string, want string) bool {
	for _, h := range hosts {
		if h == want {
			return true
		}
	}
	return false
}

func TestDedicatedNodeHiddenUntilInstanceBound(t *testing.T) {
	_, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	custToken := registerCustomer(t, srvURL, "o4-group@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)
	rules := createSessionForwardRules(t, srvURL, custToken, instanceID, []int{testLocalRulePort0})

	groupID := postOperatorNodeGroup(t, srvURL, opToken, "vip-a")

	respPub := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"o4-public-node",
		"host":"o4-public.example",
		"dialAddrs":["203.0.113.80"],
		"egressIps":["203.0.113.81"],
		"region":"cn",
		"isp":""
	}`))
	var pub struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respPub.Body).Decode(&pub)
	respPub.Body.Close()

	dedicatedBody, _ := json.Marshal(map[string]any{
		"name":        "o4-vip-node",
		"host":        "o4-vip.example",
		"dialAddrs":   []string{"203.0.113.90"},
		"egressIps":   []string{"203.0.113.91"},
		"region":      "cn",
		"isp":         "",
		"nodeGroupId": groupID,
	})
	respDed := postOperatorNode(t, srvURL, opToken, dedicatedBody)
	var ded struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respDed.Body).Decode(&ded)
	respDed.Body.Close()

	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, pub.ID, pub.Secret,
		[]int{rules[0].nodePort}, strings.Repeat("p", 64))
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, ded.ID, ded.Secret,
		[]int{rules[0].nodePort}, strings.Repeat("d", 64))

	hosts := sessionAccessPointHosts(t, srvURL, instanceID, keyPlain)
	if hostsContain(hosts, "o4-vip.example") {
		t.Fatalf("dedicated node visible before bind: %v", hosts)
	}
	if !hostsContain(hosts, "o4-public.example") {
		t.Fatalf("public node missing: %v", hosts)
	}

	patchBody, _ := json.Marshal(map[string]string{"nodeGroupId": groupID})
	resp, _ := patchOperatorInstance(t, srvURL, opToken, instanceID, patchBody)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bind group: %d", resp.StatusCode)
	}

	hosts = sessionAccessPointHosts(t, srvURL, instanceID, keyPlain)
	if !hostsContain(hosts, "o4-vip.example") {
		t.Fatalf("dedicated node missing after bind: %v", hosts)
	}
}