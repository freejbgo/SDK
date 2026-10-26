package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsWhitespaceOnlyHost(t *testing.T) {
	rejectOperatorNodeHost(t, "   ", "node-p316", 250, 251)
}
