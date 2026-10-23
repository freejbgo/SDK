package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginIPv6Loopback(t *testing.T) {
	rejectOriginHost(t, "::1")
}
