package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginLabel64(t *testing.T) {
	rejectOriginHost(t, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
}
