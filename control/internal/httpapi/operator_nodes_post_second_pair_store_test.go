package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestPostOperatorNodeStoresCanonicalDialAddr6(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p405",
		"host":"node-p405.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["2001:0DB8::1"],
		"egressIps6":["2001:0DB8::2"],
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

	stored := queryNodeV6Dial(t, pool, ctx, out.ID)
	if stored != "2001:db8::1" {
		t.Fatalf("host(v6 dial): %q", stored)
	}
}

func TestPostOperatorNodeStoresCanonicalEgressIP6(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p406",
		"host":"node-p406.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["2001:0DB8::1"],
		"egressIps6":["2001:0DB8::2"],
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

	stored := queryNodeV6Egress(t, pool, ctx, out.ID)
	if stored != "2001:db8::2" {
		t.Fatalf("host(v6 egress): %q", stored)
	}
}

func TestPostOperatorNodeStoresIPv4DialAddr6(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p407",
		"host":"node-p407.example",
		"dialAddrs":["203.0.113.20"],
		"egressIps":["203.0.113.21"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["2001:db8::2"],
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

	stored := queryNodeV4Dial(t, pool, ctx, out.ID)
	if stored != "203.0.113.20" {
		t.Fatalf("host(v4 dial): %q", stored)
	}
}

func TestPostOperatorNodeStoresUnmappedDialAddr6(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p408",
		"host":"node-p408.example",
		"dialAddrs":["::ffff:203.0.113.20"],
		"egressIps":["203.0.113.21"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["2001:db8::2"],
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

	stored := queryNodeV4Dial(t, pool, ctx, out.ID)
	if stored != "203.0.113.20" {
		t.Fatalf("host(v4 dial): %q", stored)
	}
}

func TestPostOperatorNodeStoresUnmappedEgressIP6(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p409",
		"host":"node-p409.example",
		"dialAddrs":["203.0.113.20"],
		"egressIps":["203.0.113.21"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["::ffff:203.0.113.21"],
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

	stored := queryNodeV6Egress(t, pool, ctx, out.ID)
	if stored != "203.0.113.21" {
		t.Fatalf("host(v6 egress): %q", stored)
	}
}

func TestPostOperatorNodeStoresUnmappedDialAddr6AltRange(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)

	body := []byte(`{
		"name":"node-p410",
		"host":"node-p410.example",
		"dialAddrs":["203.0.113.20"],
		"egressIps":["203.0.113.21"],
		"dialAddrs6":["::ffff:198.51.100.8"],
		"egressIps6":["198.51.100.9"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}

func TestPostOperatorNodeStoresUnmappedEgressIP6AltRange(t *testing.T) {
	_, srvURL, token := setupOperatorHTTPServerWithCA(t)

	body := []byte(`{
		"name":"node-p411",
		"host":"node-p411.example",
		"dialAddrs":["203.0.113.20"],
		"egressIps":["203.0.113.21"],
		"dialAddrs6":["198.51.100.8"],
		"egressIps6":["::ffff:198.51.100.9"],
		"region":"cn",
		"isp":""
	}`)
	resp := postOperatorNode(t, srvURL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}