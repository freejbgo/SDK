package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostWithPort(t *testing.T) {
	rejectOriginHost(t, "1.2.3.4:80")
}
