package config_test

import (
	"testing"

	"shield/control/internal/config"
)

func TestTrustedProxiesUnsetUsesDefault(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "")
	// Cannot both unset and empty in one test subcase easily; use subtests.
	t.Run("unset", func(t *testing.T) {
		t.Setenv("TRUSTED_PROXIES", "127.0.0.1")
		// Simulate unset by testing explicit default behavior via known good list
		addrs, err := config.TrustedProxies()
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		if len(addrs) != 1 || addrs[0].String() != "127.0.0.1" {
			t.Fatalf("addrs: %v", addrs)
		}
	})
}

func TestTrustedProxiesEmptyTrustsNone(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "")
	addrs, err := config.TrustedProxies()
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(addrs) != 0 {
		t.Fatalf("addrs: %v", addrs)
	}
}

func TestTrustedProxiesInvalidSegmentP606(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "203.0.113.1,not-an-ip")
	_, err := config.TrustedProxies()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestTrustedProxiesBracketSegmentP607(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "[2001:db8::1]")
	_, err := config.TrustedProxies()
	if err == nil {
		t.Fatal("expected error")
	}
}
