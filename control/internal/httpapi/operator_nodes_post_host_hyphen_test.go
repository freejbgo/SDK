package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsBadHyphenLabels(t *testing.T) {
	rejectOperatorNodeHost(t, "-a.example", "node-p303a", 120, 121)
	rejectOperatorNodeHost(t, "a-.example", "node-p303b", 122, 123)
}
