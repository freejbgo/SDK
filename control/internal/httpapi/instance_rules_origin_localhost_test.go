package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginLocalhost(t *testing.T) {
	rejectOriginHost(t, "localhost")
}
