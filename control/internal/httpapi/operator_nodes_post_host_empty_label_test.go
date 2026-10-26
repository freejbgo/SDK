package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsEmptyLabelInHostname(t *testing.T) {
	rejectOperatorNodeHost(t, "a..b", "node-p305", 140, 141)
}
