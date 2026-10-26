package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsWildcardInHostname(t *testing.T) {
	rejectOperatorNodeHost(t, "*.example", "node-p306", 150, 151)
}
