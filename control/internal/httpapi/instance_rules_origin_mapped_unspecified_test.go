package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginMappedUnspecified(t *testing.T) {
	rejectOriginHost(t, "::ffff:0.0.0.0")
}
