package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginIPv6LinkLocal(t *testing.T) {
	rejectOriginHost(t, "fe80::1")
}
