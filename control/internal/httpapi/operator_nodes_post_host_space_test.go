package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsHostnameWithInteriorSpace(t *testing.T) {
	rejectOperatorNodeHost(t, "a b.example", "node-p311", 200, 201)
}
