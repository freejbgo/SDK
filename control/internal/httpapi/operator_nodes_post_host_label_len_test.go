package httpapi_test

import (
	"strings"
	"testing"
)

func TestPostOperatorNodeRejects64CharLabel(t *testing.T) {
	rejectOperatorNodeHost(t, strings.Repeat("a", 64), "node-p308", 170, 171)
}
