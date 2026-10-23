package httpapi_test

import (
	"strings"
	"testing"
)

func originHostName254Chars() string {
	a63 := strings.Repeat("a", 63)
	a62 := strings.Repeat("a", 62)
	return a63 + "." + a63 + "." + a63 + "." + a62
}

func TestPostInstanceRuleRejectsOriginHostname254Chars(t *testing.T) {
	host := originHostName254Chars()
	if len(host) != 254 {
		t.Fatalf("host len: %d", len(host))
	}
	rejectOriginHost(t, host)
}
