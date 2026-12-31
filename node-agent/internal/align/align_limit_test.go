package align_test

import (
	"context"
	"testing"

	"shield/node-agent/internal/align"
	"shield/node-agent/internal/heartbeat"
)

func TestApplyRejectsWhenDesiredExceedsMaxGlobalRules(t *testing.T) {
	t.Parallel()
	desired := make([]heartbeat.DesiredService, align.MaxGlobalRules+1)
	err := align.Apply(context.Background(), desired)
	if err == nil {
		t.Fatal("expected error when desired exceeds MaxGlobalRules")
	}
}