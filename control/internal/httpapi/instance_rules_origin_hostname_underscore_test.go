package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameUnderscore(t *testing.T) {
	rejectOriginHost(t, "a_b.example")
}
