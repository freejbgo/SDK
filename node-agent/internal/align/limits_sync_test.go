package align_test

import (
	"testing"

	"shield/node-agent/internal/align"
)

// Platform cap; must match control/internal/forwardrules.MaxGlobalRules (51200).
const controlMaxGlobalRules = 51200

func TestMaxGlobalRulesMatchesControl(t *testing.T) {
	t.Parallel()
	if align.MaxGlobalRules != controlMaxGlobalRules {
		t.Fatalf("align.MaxGlobalRules=%d want %d (control forwardrules)", align.MaxGlobalRules, controlMaxGlobalRules)
	}
}