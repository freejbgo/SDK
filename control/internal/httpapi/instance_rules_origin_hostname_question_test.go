package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameQuestion(t *testing.T) {
	rejectOriginHost(t, "a?b.example")
}
