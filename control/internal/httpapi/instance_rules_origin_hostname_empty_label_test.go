package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameEmptyLabel(t *testing.T) {
	rejectOriginHost(t, "a..b")
}
