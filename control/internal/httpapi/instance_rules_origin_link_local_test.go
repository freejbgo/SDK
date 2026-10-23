package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginLinkLocal(t *testing.T) {
	rejectOriginHost(t, "169.254.1.1")
}
