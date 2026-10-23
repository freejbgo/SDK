package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginMappedLoopback(t *testing.T) {
	rejectOriginHost(t, "::ffff:127.0.0.1")
}
