package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameOnlySpaces(t *testing.T) {
	rejectOriginHost(t, "   ")
}
