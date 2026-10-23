package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameNonASCII(t *testing.T) {
	rejectOriginHost(t, "测.example")
}
