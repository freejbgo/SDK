package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginBracketIPv6Port(t *testing.T) {
	rejectOriginHost(t, "[2001:db8::1]:80")
}
