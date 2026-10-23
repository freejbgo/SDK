package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameSpace(t *testing.T) {
	rejectOriginHost(t, "a b.example")
}
