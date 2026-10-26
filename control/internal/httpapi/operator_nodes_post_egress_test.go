package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsLoopbackEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "127.0.0.1", "node-p335", "node-p335.example", 50)
}

func TestPostOperatorNodeRejectsUnspecifiedEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "0.0.0.0", "node-p336", "node-p336.example", 51)
}

func TestPostOperatorNodeRejectsMappedUnspecifiedEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "::ffff:0.0.0.0", "node-p337", "node-p337.example", 52)
}

func TestPostOperatorNodeRejectsLinkLocalEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "169.254.1.1", "node-p338", "node-p338.example", 53)
}

func TestPostOperatorNodeRejectsMappedLinkLocalEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "::ffff:169.254.1.1", "node-p339", "node-p339.example", 54)
}

func TestPostOperatorNodeRejectsMulticastEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "224.0.1.1", "node-p340", "node-p340.example", 55)
}

func TestPostOperatorNodeRejectsMappedMulticastEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "::ffff:224.0.1.1", "node-p341", "node-p341.example", 56)
}

func TestPostOperatorNodeRejectsIPv6LinkLocalEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "fe80::1", "node-p342", "node-p342.example", 57)
}

func TestPostOperatorNodeRejectsIPv6MulticastEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "ff0e::1", "node-p343", "node-p343.example", 58)
}

func TestPostOperatorNodeRejectsIPv6LoopbackEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "::1", "node-p344", "node-p344.example", 59)
}

func TestPostOperatorNodeRejectsIPv6UnspecifiedEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "::", "node-p345", "node-p345.example", 60)
}

func TestPostOperatorNodeRejectsMappedLoopbackEgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "::ffff:127.0.0.1", "node-p346", "node-p346.example", 61)
}

func TestPostOperatorNodeRejectsEgressIPWithPort(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "1.2.3.4:80", "node-p347", "node-p347.example", 62)
}

func TestPostOperatorNodeRejectsBracketIPv6EgressIP(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "[2001:db8::1]", "node-p348", "node-p348.example", 63)
}

func TestPostOperatorNodeRejectsBracketIPv6EgressIPWithPort(t *testing.T) {
	rejectOperatorNodeEgressIP(t, "[2001:db8::1]:80", "node-p349", "node-p349.example", 64)
}
