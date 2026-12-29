package httpapi_test

import (
	"fmt"
	"testing"
)

func rejectSecondPairBadDialAddr6(t *testing.T, dialAddr6, nodeName string, primaryIPv6 bool) {
	var body string
	if primaryIPv6 {
		body = fmt.Sprintf(`{
			"name":%q,
			"host":%q,
			"dialAddrs":["2001:db8::1"],
			"egressIps":["2001:db8::2"],
			"dialAddr6":%q,
			"egressIps6":["203.0.113.40"],
			"region":"cn",
			"isp":""
		}`, nodeName, nodeName+".example", dialAddr6)
	} else {
		body = fmt.Sprintf(`{
			"name":%q,
			"host":%q,
			"dialAddrs":["203.0.113.10"],
			"egressIps":["203.0.113.11"],
			"dialAddr6":%q,
			"egressIps6":["2001:db8::40"],
			"region":"cn",
			"isp":""
		}`, nodeName, nodeName+".example", dialAddr6)
	}
	rejectOperatorNodeSecondPairBody(t, []byte(body))
}

func rejectSecondPairBadEgressIP6(t *testing.T, egressIP6, nodeName string, primaryIPv6 bool) {
	var body string
	if primaryIPv6 {
		body = fmt.Sprintf(`{
			"name":%q,
			"host":%q,
			"dialAddrs":["2001:db8::1"],
			"egressIps":["2001:db8::2"],
			"dialAddrs6":["203.0.113.40"],
			"egressIp6":%q,
			"region":"cn",
			"isp":""
		}`, nodeName, nodeName+".example", egressIP6)
	} else {
		body = fmt.Sprintf(`{
			"name":%q,
			"host":%q,
			"dialAddrs":["203.0.113.10"],
			"egressIps":["203.0.113.11"],
			"dialAddrs6":["2001:db8::40"],
			"egressIp6":%q,
			"region":"cn",
			"isp":""
		}`, nodeName, nodeName+".example", egressIP6)
	}
	rejectOperatorNodeSecondPairBody(t, []byte(body))
}

func TestPostOperatorNodeRejectsSecondDialAddr6Loopback(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "127.0.0.1", "node-p383", true)
}

func TestPostOperatorNodeRejectsSecondDialAddr6Unspecified(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "0.0.0.0", "node-p384", true)
}

func TestPostOperatorNodeRejectsSecondDialAddr6LinkLocal(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "169.254.1.1", "node-p385", true)
}

func TestPostOperatorNodeRejectsSecondDialAddr6Multicast(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "224.0.1.1", "node-p386", true)
}

func TestPostOperatorNodeRejectsSecondDialAddr6IPv6LinkLocal(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "fe80::1", "node-p387", false)
}

func TestPostOperatorNodeRejectsSecondDialAddr6IPv6Multicast(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "ff0e::1", "node-p388", false)
}

func TestPostOperatorNodeRejectsSecondDialAddr6IPv6Loopback(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "::1", "node-p389", false)
}

func TestPostOperatorNodeRejectsSecondDialAddr6IPv6Unspecified(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "::", "node-p390", false)
}

func TestPostOperatorNodeRejectsSecondDialAddr6WithPort(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "1.2.3.4:80", "node-p391", false)
}

func TestPostOperatorNodeRejectsSecondDialAddr6BracketIPv6(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "[2001:db8::1]", "node-p392", false)
}

func TestPostOperatorNodeRejectsSecondDialAddr6BracketIPv6WithPort(t *testing.T) {
	rejectSecondPairBadDialAddr6(t, "[2001:db8::1]:80", "node-p393", false)
}

func TestPostOperatorNodeRejectsSecondEgressIP6Loopback(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "127.0.0.1", "node-p394", true)
}

func TestPostOperatorNodeRejectsSecondEgressIP6Unspecified(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "0.0.0.0", "node-p395", true)
}

func TestPostOperatorNodeRejectsSecondEgressIP6LinkLocal(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "169.254.1.1", "node-p396", true)
}

func TestPostOperatorNodeRejectsSecondEgressIP6Multicast(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "224.0.1.1", "node-p397", true)
}

func TestPostOperatorNodeRejectsSecondEgressIP6IPv6LinkLocal(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "fe80::1", "node-p398", false)
}

func TestPostOperatorNodeRejectsSecondEgressIP6IPv6Multicast(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "ff0e::1", "node-p399", false)
}

func TestPostOperatorNodeRejectsSecondEgressIP6IPv6Loopback(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "::1", "node-p400", false)
}

func TestPostOperatorNodeRejectsSecondEgressIP6IPv6Unspecified(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "::", "node-p401", false)
}

func TestPostOperatorNodeRejectsSecondEgressIP6WithPort(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "1.2.3.4:80", "node-p402", false)
}

func TestPostOperatorNodeRejectsSecondEgressIP6BracketIPv6(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "[2001:db8::1]", "node-p403", false)
}

func TestPostOperatorNodeRejectsSecondEgressIP6BracketIPv6WithPort(t *testing.T) {
	rejectSecondPairBadEgressIP6(t, "[2001:db8::1]:80", "node-p404", false)
}
