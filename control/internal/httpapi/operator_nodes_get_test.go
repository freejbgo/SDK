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

func getOperatorNodes(t *testing.T, srvURL, token string) ([]byte, int) {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/operator/nodes", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return raw, resp.StatusCode
}

func TestGetOperatorNodesFreshNodeFields(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)

	body := []byte(`{
		"name":"node-p365",
		"host":"node-p365.example",
		"dialAddrs":["203.0.113.104"],
		"egressIps":["203.0.113.105"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status: %d", resp.StatusCode)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create: %v", err)
	}

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d body=%s", status, raw)
	}
	if strings.Contains(string(raw), "secret") ||
		strings.Contains(string(raw), "serverKeyPem") ||
		strings.Contains(string(raw), "serverCertPem") {
		t.Fatalf("list response contains credentials: %s", raw)
	}

	var list struct {
		Items []struct {
			ID              string          `json:"id"`
			SpkiSha256      json.RawMessage `json:"spkiSha256"`
			LastHeartbeatAt json.RawMessage `json:"lastHeartbeatAt"`
			ListenPorts     []int           `json:"listenPorts"`
			DialAddrs6      []string `json:"dialAddrs6"`
			EgressIPs6      []string `json:"egressIps6"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	var found bool
	for _, item := range list.Items {
		if item.ID != created.ID {
			continue
		}
		found = true
		if string(item.SpkiSha256) != "null" {
			t.Fatalf("spkiSha256: %s", item.SpkiSha256)
		}
		if string(item.LastHeartbeatAt) != "null" {
			t.Fatalf("lastHeartbeatAt: %s", item.LastHeartbeatAt)
		}
		if item.ListenPorts == nil || len(item.ListenPorts) != 0 {
			t.Fatalf("listenPorts: %v", item.ListenPorts)
		}
	}
	if !found {
		t.Fatal("created node missing from list")
	}
}

func TestGetOperatorNodesReturnsAllWithoutNextCursor(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	for i := 0; i < 21; i++ {
		name := fmt.Sprintf("node-p366-%02d", i)
		host := fmt.Sprintf("node-p366-%02d.example", i)
		dial := fmt.Sprintf("203.0.113.%d", 110+i)
		egress := fmt.Sprintf("203.0.113.%d", 140+i)
		insertTestAccessNode(t, pool, ctx, name, host, dial, egress)
	}

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d body=%s", status, raw)
	}
	if strings.Contains(string(raw), "nextCursor") {
		t.Fatalf("response contains nextCursor: %s", raw)
	}
	var list struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(list.Items) != 21 {
		t.Fatalf("items length: %d", len(list.Items))
	}
}

func TestGetOperatorNodesDialAddrText(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNode(t, pool, ctx, "node-p367", "node-p367.example", "203.0.113.10", "203.0.113.12")

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			Name     string `json:"name"`
			DialAddrs []string `json:"dialAddrs"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.Name == "node-p367" && len(item.DialAddrs) == 1 && item.DialAddrs[0] == "203.0.113.10" {
			return
		}
	}
	t.Fatalf("dialAddrs not found in %s", raw)
}

func TestGetOperatorNodesEgressIPText(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNode(t, pool, ctx, "node-p368", "node-p368.example", "203.0.113.13", "203.0.113.10")

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			Name     string `json:"name"`
			EgressIPs []string `json:"egressIps"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.Name == "node-p368" && len(item.EgressIPs) == 1 && item.EgressIPs[0] == "203.0.113.10" {
			return
		}
	}
	t.Fatalf("egressIps not found in %s", raw)
}

func TestGetOperatorNodesIPv6DialAddrText(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNodeAddrs(t, pool, ctx, "node-p369", "node-p369.example",
		"2001:db8::1", "2001:db8::2", "203.0.113.20", "")

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			Name     string `json:"name"`
			DialAddrs6 []string `json:"dialAddrs6"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.Name == "node-p369" && len(item.DialAddrs6) == 1 && item.DialAddrs6[0] == "2001:db8::1" {
			return
		}
	}
	t.Fatalf("dialAddrs6 not found in %s", raw)
}

func TestGetOperatorNodesIPv6EgressIPText(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNode(t, pool, ctx, "node-p370", "node-p370.example", "203.0.113.10", "2001:db8::1")

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			Name     string `json:"name"`
			EgressIPs []string `json:"egressIps"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.Name == "node-p370" && len(item.EgressIPs) == 1 && item.EgressIPs[0] == "2001:db8::1" {
			return
		}
	}
	t.Fatalf("egressIps not found in %s", raw)
}

func TestGetOperatorNodesIncludesEmptySecondPairArraysP437(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)

	body := []byte(`{
		"name":"node-p437",
		"host":"node-p437.example",
		"dialAddrs":["203.0.113.160"],
		"egressIps":["203.0.113.161"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create status: %d", resp.StatusCode)
	}

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		d6, ok := item["dialAddrs6"]
		if !ok {
			continue
		}
		if string(d6) != "[]" || string(item["egressIps6"]) != "[]" {
			t.Fatalf("second pair fields: dialAddrs6=%s egressIps6=%s", d6, item["egressIps6"])
		}
		return
	}
	t.Fatalf("node with dialAddrs6 key not found in %s", raw)
}

func TestGetOperatorNodesIPv6DialAddr6TextP438(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNodeAddrs(t, pool, ctx, "node-p438", "node-p438.example",
		"203.0.113.10", "203.0.113.11", "2001:db8::1", "2001:db8::2")

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			Name      string `json:"name"`
			DialAddrs6 []string `json:"dialAddrs6"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.Name == "node-p438" && len(item.DialAddrs6) == 1 && item.DialAddrs6[0] == "2001:db8::1" {
			return
		}
	}
	t.Fatalf("dialAddrs6 not found in %s", raw)
}

func TestGetOperatorNodesIPv6EgressIP6TextP439(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNodeAddrs(t, pool, ctx, "node-p439", "node-p439.example",
		"203.0.113.12", "203.0.113.13", "2001:db8::1", "2001:db8::2")

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			Name      string `json:"name"`
			EgressIPs6 []string `json:"egressIps6"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.Name == "node-p439" && len(item.EgressIPs6) == 1 && item.EgressIPs6[0] == "2001:db8::2" {
			return
		}
	}
	t.Fatalf("egressIps6 not found in %s", raw)
}

func TestGetOperatorNodesIPv4DialAddr6TextP440(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNodeAddrs(t, pool, ctx, "node-p440", "node-p440.example",
		"2001:db8::1", "2001:db8::2", "203.0.113.20", "203.0.113.21")

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			Name      string `json:"name"`
			DialAddrs []string `json:"dialAddrs"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.Name == "node-p440" && len(item.DialAddrs) == 1 && item.DialAddrs[0] == "203.0.113.20" {
			return
		}
	}
	t.Fatalf("dialAddrs not found in %s", raw)
}

func TestGetOperatorNodesIPv4EgressIP6TextP441(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	insertTestAccessNodeAddrs(t, pool, ctx, "node-p441", "node-p441.example",
		"2001:db8::3", "2001:db8::4", "203.0.113.22", "203.0.113.21")

	raw, status := getOperatorNodes(t, srvURL, token)
	if status != http.StatusOK {
		t.Fatalf("list status: %d", status)
	}
	var list struct {
		Items []struct {
			Name      string `json:"name"`
			EgressIPs []string `json:"egressIps"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, item := range list.Items {
		if item.Name == "node-p441" && len(item.EgressIPs) == 1 && item.EgressIPs[0] == "203.0.113.21" {
			return
		}
	}
	t.Fatalf("egressIps not found in %s", raw)
}
