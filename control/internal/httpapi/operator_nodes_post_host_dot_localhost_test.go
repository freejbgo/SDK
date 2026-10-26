package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsDotLocalhostHostname(t *testing.T) {
	rejectOperatorNodeHost(t, "foo.localhost", "node-p307", 160, 161)
}
