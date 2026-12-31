package httpapi_test

import (
	"fmt"
	"testing"
)

func rejectBadDialAddrs6Element(t *testing.T, dialAddrs6, nodeName string, primaryIPv6 bool) {
	var body string
	if primaryIPv6 {
		body = fmt.Sprintf(`{
			"name":%q,
			"host":%q,
			"dialAddrs":["2001:db8::1"],
			"egressIps":["2001:db8::2"],
			"dialAddrs6":[%q],
			"egressIps6":["203.0.113.40"],
			"region":"cn",
			"isp":""
		}`, nodeName, nodeName+".example", dialAddrs6)
	} else {
		body = fmt.Sprintf(`{
			"name":%q,
			"host":%q,
			"dialAddrs":["203.0.113.10"],
			"egressIps":["203.0.113.11"],
			"dialAddrs6":[%q],
			"egressIps6":["2001:db8::40"],
			"region":"cn",
			"isp":""
		}`, nodeName, nodeName+".example", dialAddrs6)
	}
	rejectOperatorNodeBadRequestBody(t, []byte(body))
}

func rejectBadEgressIps6Element(t *testing.T, egressIps6, nodeName string, primaryIPv6 bool) {
	var body string
	if primaryIPv6 {
		body = fmt.Sprintf(`{
			"name":%q,
			"host":%q,
			"dialAddrs":["2001:db8::1"],
			"egressIps":["2001:db8::2"],
			"dialAddrs6":["203.0.113.40"],
			"egressIps6":[%q],
			"region":"cn",
			"isp":""
		}`, nodeName, nodeName+".example", egressIps6)
	} else {
		body = fmt.Sprintf(`{
			"name":%q,
			"host":%q,
			"dialAddrs":["203.0.113.10"],
			"egressIps":["203.0.113.11"],
			"dialAddrs6":["2001:db8::40"],
			"egressIps6":[%q],
			"region":"cn",
			"isp":""
		}`, nodeName, nodeName+".example", egressIps6)
	}
	rejectOperatorNodeBadRequestBody(t, []byte(body))
}

func TestPostOperatorNodeRejectsDialAddrs6LoopbackP383(t *testing.T) {
	rejectBadDialAddrs6Element(t, "127.0.0.1", "node-p383", true)
}

func TestPostOperatorNodeRejectsDialAddrs6UnspecifiedP384(t *testing.T) {
	rejectBadDialAddrs6Element(t, "0.0.0.0", "node-p384", true)
}

func TestPostOperatorNodeRejectsDialAddrs6LinkLocalP385(t *testing.T) {
	rejectBadDialAddrs6Element(t, "169.254.1.1", "node-p385", true)
}

func TestPostOperatorNodeRejectsDialAddrs6MulticastP386(t *testing.T) {
	rejectBadDialAddrs6Element(t, "224.0.1.1", "node-p386", true)
}

func TestPostOperatorNodeRejectsDialAddrs6IPv6LinkLocalP387(t *testing.T) {
	rejectBadDialAddrs6Element(t, "fe80::1", "node-p387", false)
}

func TestPostOperatorNodeRejectsDialAddrs6IPv6MulticastP388(t *testing.T) {
	rejectBadDialAddrs6Element(t, "ff0e::1", "node-p388", false)
}

func TestPostOperatorNodeRejectsDialAddrs6IPv6LoopbackP389(t *testing.T) {
	rejectBadDialAddrs6Element(t, "::1", "node-p389", false)
}

func TestPostOperatorNodeRejectsDialAddrs6IPv6UnspecifiedP390(t *testing.T) {
	rejectBadDialAddrs6Element(t, "::", "node-p390", false)
}

func TestPostOperatorNodeRejectsDialAddrs6WithPortP391(t *testing.T) {
	rejectBadDialAddrs6Element(t, "1.2.3.4:80", "node-p391", false)
}

func TestPostOperatorNodeRejectsDialAddrs6BracketIPv6P392(t *testing.T) {
	rejectBadDialAddrs6Element(t, "[2001:db8::1]", "node-p392", false)
}

func TestPostOperatorNodeRejectsDialAddrs6BracketIPv6WithPortP393(t *testing.T) {
	rejectBadDialAddrs6Element(t, "[2001:db8::1]:80", "node-p393", false)
}

func TestPostOperatorNodeRejectsEgressIps6LoopbackP394(t *testing.T) {
	rejectBadEgressIps6Element(t, "127.0.0.1", "node-p394", true)
}

func TestPostOperatorNodeRejectsEgressIps6UnspecifiedP395(t *testing.T) {
	rejectBadEgressIps6Element(t, "0.0.0.0", "node-p395", true)
}

func TestPostOperatorNodeRejectsEgressIps6LinkLocalP396(t *testing.T) {
	rejectBadEgressIps6Element(t, "169.254.1.1", "node-p396", true)
}

func TestPostOperatorNodeRejectsEgressIps6MulticastP397(t *testing.T) {
	rejectBadEgressIps6Element(t, "224.0.1.1", "node-p397", true)
}

func TestPostOperatorNodeRejectsEgressIps6IPv6LinkLocalP398(t *testing.T) {
	rejectBadEgressIps6Element(t, "fe80::1", "node-p398", false)
}

func TestPostOperatorNodeRejectsEgressIps6IPv6MulticastP399(t *testing.T) {
	rejectBadEgressIps6Element(t, "ff0e::1", "node-p399", false)
}

func TestPostOperatorNodeRejectsEgressIps6IPv6LoopbackP400(t *testing.T) {
	rejectBadEgressIps6Element(t, "::1", "node-p400", false)
}

func TestPostOperatorNodeRejectsEgressIps6IPv6UnspecifiedP401(t *testing.T) {
	rejectBadEgressIps6Element(t, "::", "node-p401", false)
}

func TestPostOperatorNodeRejectsEgressIps6WithPortP402(t *testing.T) {
	rejectBadEgressIps6Element(t, "1.2.3.4:80", "node-p402", false)
}

func TestPostOperatorNodeRejectsEgressIps6BracketIPv6P403(t *testing.T) {
	rejectBadEgressIps6Element(t, "[2001:db8::1]", "node-p403", false)
}

func TestPostOperatorNodeRejectsEgressIps6BracketIPv6WithPortP404(t *testing.T) {
	rejectBadEgressIps6Element(t, "[2001:db8::1]:80", "node-p404", false)
}