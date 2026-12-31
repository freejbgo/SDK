package httpapi_test

// Named ports for HTTP API tests: JSON fields and DB seed values for customer localPort,
// operator-assigned nodePort, and node heartbeat listeningPorts. They are not ephemeral
// loopback binds in these tests; naming them avoids scattering magic numbers across files.

const (
	testLocalRulePort0 = 15000
	testLocalRulePort1 = 15001
	testLocalRulePort2 = 15002
	testLocalRulePort3 = 15003
	testLocalRulePort4 = 15004
	testLocalRulePort5 = 15005
	testLocalRulePort6 = 15006

	testNodePortA = 20001
	testNodePortB = 20002
	testNodePortC = 20003
	testNodePortD = 20004

	testListenPortBelowForwardRange = 14335
	testListenPortAboveForwardRange = 65536
	testListenPortAltInForwardRange = 21000

	testWellKnownHTTPPort = 80

	testForwardNodePortMin       = 14336
	testForwardNodePortMax       = 65535
	testGlobalLimitLocalPortBase = 14000
	testGlobalLimitNodePortBase  = 14336
	testListOriginSeedLocalPort  = 15010

	testOriginTrimLocalPortA = 15020
	testOriginTrimLocalPortB = 15021

	testListOtherCustomerLocalPort = 15099
	testListOtherCustomerNodePort  = 20099
)
