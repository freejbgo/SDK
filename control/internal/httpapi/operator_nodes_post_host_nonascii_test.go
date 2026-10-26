package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsNonASCIIHostname(t *testing.T) {
	rejectOperatorNodeHost(t, "测.example", "node-p313", 220, 221)
}
