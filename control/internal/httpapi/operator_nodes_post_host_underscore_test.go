package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsUnderscoreInHostname(t *testing.T) {
	rejectOperatorNodeHost(t, "a_b.example", "node-p304", 130, 131)
}
