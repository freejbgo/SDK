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
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"dialAddr6":"2001:0DB8::1",
		"egressIp6":"2001:0DB8::2",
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

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host(dial_addr6) FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "2001:db8::1" {
		t.Fatalf("host(dial_addr6): %q", stored)
	}
}

func TestPostOperatorNodeStoresCanonicalEgressIP6(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p406",
		"host":"node-p406.example",
		"dialAddr":"203.0.113.10",
		"egressIp":"203.0.113.11",
		"dialAddr6":"2001:0DB8::1",
		"egressIp6":"2001:0DB8::2",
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

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host(egress_ip6) FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "2001:db8::2" {
		t.Fatalf("host(egress_ip6): %q", stored)
	}
}

func TestPostOperatorNodeStoresIPv4DialAddr6(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p407",
		"host":"node-p407.example",
		"dialAddr":"2001:db8::1",
		"egressIp":"2001:db8::2",
		"dialAddr6":"203.0.113.20",
		"egressIp6":"203.0.113.21",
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

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host(dial_addr6) FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "203.0.113.20" {
		t.Fatalf("host(dial_addr6): %q", stored)
	}
}

func TestPostOperatorNodeStoresUnmappedDialAddr6(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p408",
		"host":"node-p408.example",
		"dialAddr":"2001:db8::1",
		"egressIp":"2001:db8::2",
		"dialAddr6":"::ffff:203.0.113.20",
		"egressIp6":"203.0.113.21",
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

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host(dial_addr6) FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "203.0.113.20" {
		t.Fatalf("host(dial_addr6): %q", stored)
	}
}

func TestPostOperatorNodeStoresUnmappedEgressIP6(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p409",
		"host":"node-p409.example",
		"dialAddr":"2001:db8::1",
		"egressIp":"2001:db8::2",
		"dialAddr6":"203.0.113.20",
		"egressIp6":"::ffff:203.0.113.21",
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

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host(egress_ip6) FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "203.0.113.21" {
		t.Fatalf("host(egress_ip6): %q", stored)
	}
}

func TestPostOperatorNodeStoresUnmappedDialAddr6AltRange(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p410",
		"host":"node-p410.example",
		"dialAddr":"2001:db8::1",
		"egressIp":"2001:db8::2",
		"dialAddr6":"::ffff:198.51.100.8",
		"egressIp6":"198.51.100.9",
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

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host(dial_addr6) FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "198.51.100.8" {
		t.Fatalf("host(dial_addr6): %q", stored)
	}
}

func TestPostOperatorNodeStoresUnmappedEgressIP6AltRange(t *testing.T) {
	pool, srvURL, token := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()

	body := []byte(`{
		"name":"node-p411",
		"host":"node-p411.example",
		"dialAddr":"2001:db8::1",
		"egressIp":"2001:db8::2",
		"dialAddr6":"198.51.100.8",
		"egressIp6":"::ffff:198.51.100.9",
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

	var stored string
	if err := pool.QueryRow(ctx, "SELECT host(egress_ip6) FROM access_nodes WHERE id = $1", out.ID).Scan(&stored); err != nil {
		t.Fatalf("row: %v", err)
	}
	if stored != "198.51.100.9" {
		t.Fatalf("host(egress_ip6): %q", stored)
	}
}
