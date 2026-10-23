package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginIPv6Unspecified(t *testing.T) {
	rejectOriginHost(t, "::")
}
