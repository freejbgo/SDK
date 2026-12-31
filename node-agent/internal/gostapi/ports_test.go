package gostapi_test

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"testing"

	"shield/node-agent/internal/gostapi"
)

func TestRuleListenPortsDataListNullP671(t *testing.T) {
	raw := []byte(`{"data":{"count":0,"list":null}}`)
	ports, err := gostapi.RuleListenPorts(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(ports) != 0 {
		t.Fatalf("ports: %v", ports)
	}
}

func TestRuleListenPortsDataListP649(t *testing.T) {
	p1 := mustEphemeralTCPPort(t)
	p2 := mustEphemeralTCPPort(t)
	raw := []byte(fmt.Sprintf(
		`{"data":{"list":[{"name":"api","addr":":18081"},{"name":"rule-a","addr":%q},{"name":"rule-b","addr":%q}]}}`,
		colonPort(p1), colonPort(p2),
	))
	ports, err := gostapi.RuleListenPorts(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{p1, p2}
	sort.Ints(want)
	if len(ports) != len(want) {
		t.Fatalf("ports: %v want %v", ports, want)
	}
	for i := range want {
		if ports[i] != want[i] {
			t.Fatalf("ports[%d]: %d want %d", i, ports[i], want[i])
		}
	}
}

func mustEphemeralTCPPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func colonPort(port int) string {
	return ":" + strconv.Itoa(port)
}
