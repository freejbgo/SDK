package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginMappedMulticast(t *testing.T) {
	rejectOriginHost(t, "::ffff:224.0.1.1")
}
