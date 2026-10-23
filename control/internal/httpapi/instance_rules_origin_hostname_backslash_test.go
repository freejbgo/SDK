package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameBackslash(t *testing.T) {
	rejectOriginHost(t, "a\\b.example")
}
