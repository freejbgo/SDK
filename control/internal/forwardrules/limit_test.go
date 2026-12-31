package forwardrules_test

import (
	"testing"

	"shield/control/internal/forwardrules"
)

func TestNodePortPoolFitsMaxGlobalRulesWithinTCP(t *testing.T) {
	t.Parallel()
	slots := forwardrules.NodePortMax - forwardrules.NodePortMin + 1
	if slots != forwardrules.MaxGlobalRules {
		t.Fatalf("port pool %d slots, MaxGlobalRules %d", slots, forwardrules.MaxGlobalRules)
	}
	if forwardrules.NodePortMax > 65535 {
		t.Fatalf("NodePortMax %d exceeds TCP port limit 65535", forwardrules.NodePortMax)
	}
}