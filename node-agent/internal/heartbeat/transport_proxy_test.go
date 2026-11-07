package heartbeat_test

import (
	"net/http"
	"testing"

	"shield/node-agent/internal/heartbeat"
)

func TestHeartbeatTransportIgnoresProxyEnvP622(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:9")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:9")

	req, err := http.NewRequest(http.MethodPost, "https://shield.example/v1/node/heartbeat", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	u, err := heartbeat.ProxyForTest(req)
	if err != nil {
		t.Fatalf("proxy: %v", err)
	}
	if u != nil {
		t.Fatalf("proxy = %v, want nil", u)
	}
}
