package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginMappedLinkLocal(t *testing.T) {
	rejectOriginHost(t, "::ffff:169.254.1.1")
}
