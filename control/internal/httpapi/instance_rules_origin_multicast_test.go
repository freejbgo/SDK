package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginMulticast(t *testing.T) {
	rejectOriginHost(t, "224.0.1.1")
}
