package config_test

import (
	"testing"

	"shield/control/internal/config"
)

func TestHTTPAddrRejectsWildcard(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:8080", ":8080"} {
		t.Setenv("HTTP_ADDR", addr)
		_, err := config.HTTPAddr()
		if err == nil {
			t.Fatalf("HTTP_ADDR=%q: expected error", addr)
		}
	}
}
