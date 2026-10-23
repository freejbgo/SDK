package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameAt(t *testing.T) {
	rejectOriginHost(t, "a@b.example")
}
