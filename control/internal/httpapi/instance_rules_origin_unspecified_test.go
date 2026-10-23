package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginUnspecified(t *testing.T) {
	rejectOriginHost(t, "0.0.0.0")
}
