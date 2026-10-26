package httpapi_test

import "testing"

func TestPostOperatorNodeRejectsLoopbackDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "127.0.0.1", "node-p317", "node-p317.example", 252)
}

func TestPostOperatorNodeRejectsUnspecifiedDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "0.0.0.0", "node-p318", "node-p318.example", 253)
}

func TestPostOperatorNodeRejectsMappedUnspecifiedDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "::ffff:0.0.0.0", "node-p319", "node-p319.example", 254)
}

func TestPostOperatorNodeRejectsLinkLocalDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "169.254.1.1", "node-p320", "node-p320.example", 10)
}

func TestPostOperatorNodeRejectsMappedLinkLocalDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "::ffff:169.254.1.1", "node-p321", "node-p321.example", 11)
}

func TestPostOperatorNodeRejectsMulticastDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "224.0.1.1", "node-p322", "node-p322.example", 12)
}

func TestPostOperatorNodeRejectsMappedMulticastDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "::ffff:224.0.1.1", "node-p323", "node-p323.example", 13)
}

func TestPostOperatorNodeRejectsIPv6LinkLocalDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "fe80::1", "node-p324", "node-p324.example", 14)
}

func TestPostOperatorNodeRejectsIPv6MulticastDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "ff0e::1", "node-p325", "node-p325.example", 15)
}

func TestPostOperatorNodeRejectsIPv6LoopbackDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "::1", "node-p326", "node-p326.example", 16)
}

func TestPostOperatorNodeRejectsIPv6UnspecifiedDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "::", "node-p327", "node-p327.example", 17)
}

func TestPostOperatorNodeRejectsMappedLoopbackDialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "::ffff:127.0.0.1", "node-p328", "node-p328.example", 18)
}

func TestPostOperatorNodeRejectsDialAddrWithPort(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "1.2.3.4:80", "node-p329", "node-p329.example", 19)
}

func TestPostOperatorNodeRejectsBracketIPv6DialAddr(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "[2001:db8::1]", "node-p330", "node-p330.example", 20)
}

func TestPostOperatorNodeRejectsBracketIPv6DialAddrWithPort(t *testing.T) {
	rejectOperatorNodeDialAddr(t, "[2001:db8::1]:80", "node-p331", "node-p331.example", 21)
}
