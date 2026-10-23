package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameHash(t *testing.T) {
	rejectOriginHost(t, "a#b.example")
}
