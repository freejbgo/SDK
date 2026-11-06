package gostapi_test

import (
	"testing"

	"shield/node-agent/internal/gostapi"
)

func TestRuleListenPortsDataListP649(t *testing.T) {
	raw := []byte(`{"data":{"list":[{"name":"api","addr":":18081"},{"name":"rule-a","addr":":27001"},{"name":"rule-b","addr":":27003"}]}}`)
	ports, err := gostapi.RuleListenPorts(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{27001, 27003}
	if len(ports) != len(want) {
		t.Fatalf("ports: %v want %v", ports, want)
	}
	for i := range want {
		if ports[i] != want[i] {
			t.Fatalf("ports[%d]: %d want %d", i, ports[i], want[i])
		}
	}
}
