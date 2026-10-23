package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameWildcard(t *testing.T) {
	rejectOriginHost(t, "*.example")
}
