package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsLoopbackEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "127.0.0.1", "node-p335", "node-p335.example", 50)
}
