package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginIPv6Multicast(t *testing.T) {
	rejectOriginHost(t, "ff0e::1")
}
