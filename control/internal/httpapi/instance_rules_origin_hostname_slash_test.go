package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameSlash(t *testing.T) {
	rejectOriginHost(t, "a/b.example")
}
