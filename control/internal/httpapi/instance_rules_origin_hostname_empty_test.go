package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameEmpty(t *testing.T) {
	rejectOriginHost(t, "")
}
