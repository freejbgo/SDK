package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsHostnameWithSlash(t *testing.T) {
	rejectOperatorNodeHost(t, "a/b.example", "node-p312", 210, 211)
}
