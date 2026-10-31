package agent_test

import (
	"net/http"
	"testing"

	"shield/node-agent/internal/agent"
	"shield/node-agent/internal/gostapi"
)

func TestApplyHeartbeatStatus500DisallowsGostAPIP630(t *testing.T) {
	gostapi.AllowMutatingAPI()
	code, stop := agent.ApplyHeartbeatStatusForTest(http.StatusInternalServerError)
	if stop || code != 0 {
		t.Fatalf("apply: code=%d stop=%v", code, stop)
	}
	if gostapi.MutatingAllowed() {
		t.Fatal("expected mutating gost API to be disallowed after HTTP 500")
	}
}
