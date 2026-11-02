package heartbeat

import (
	"encoding/json"
	"sort"
	"strings"
)

// DesiredRuleListenPorts collects listen ports from desired rule services, sorted ascending.
func DesiredRuleListenPorts(services []DesiredService) []int {
	ports := make([]int, 0, len(services))
	for _, s := range services {
		if !isRuleName(s.Name) {
			continue
		}
		ports = append(ports, s.ListenPort)
	}
	sort.Ints(ports)
	return ports
}

// RuleListenPortsMatch reports whether gost and desired rule port sets are equal.
func RuleListenPortsMatch(gostPorts []int, desired []DesiredService) bool {
	want := DesiredRuleListenPorts(desired)
	if len(gostPorts) != len(want) {
		return false
	}
	for i := range want {
		if gostPorts[i] != want[i] {
			return false
		}
	}
	return true
}

func isRuleName(name string) bool {
	return strings.HasPrefix(name, "rule-")
}

// BuildReportBody returns a heartbeat JSON body after an alignment attempt (§10).
func BuildReportBody(configEpoch int, gostOk bool, listeningPorts []int) ([]byte, error) {
	spki, err := loadSPKIForHeartbeat()
	if err != nil {
		return nil, err
	}
	if listeningPorts == nil {
		listeningPorts = []int{}
	}
	return json.Marshal(map[string]any{
		"configEpoch":    configEpoch,
		"gostOk":         gostOk,
		"listeningPorts": listeningPorts,
		"spkiSha256":     spki,
	})
}
