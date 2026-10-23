package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginDotLocalhost(t *testing.T) {
	rejectOriginHost(t, "foo.localhost")
}
