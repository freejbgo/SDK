package httpapi

import (
	"net/http"
	"testing"

	"shield/control/internal/ipaccess"
)

func TestIPAccessScopeForPath(t *testing.T) {
	if ipAccessScopeForPath("/healthz", http.MethodGet) != "" {
		t.Fatal("healthz")
	}
	if ipAccessScopeForPath("/v1/node/heartbeat", http.MethodPost) != "" {
		t.Fatal("heartbeat")
	}
	if s := ipAccessScopeForPath("/v1/session", http.MethodPost); s != "" {
		t.Fatalf("session post uses per-instance policy %q", s)
	}
	if s := ipAccessScopeForPath("/v1/session/release", http.MethodPost); s != "" {
		t.Fatalf("session release uses per-instance policy %q", s)
	}
	if s := ipAccessScopeForPath("/v1/auth/login", http.MethodPost); s != ipaccess.ScopeControl {
		t.Fatalf("control %q", s)
	}
}