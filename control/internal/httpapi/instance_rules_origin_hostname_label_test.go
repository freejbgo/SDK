package httpapi_test

import "testing"

func TestPostInstanceRuleRejectsOriginHostnameBadHyphenLabels(t *testing.T) {
	rejectOriginHost(t, "-a.example")
	rejectOriginHost(t, "a-.example")
}
