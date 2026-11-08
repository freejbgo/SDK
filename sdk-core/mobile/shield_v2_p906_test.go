package mobile

import (
	"testing"

	sdkcore "shield/sdk-core"
)

func TestMobileV2BridgeP906(t *testing.T) {
	var s Shield
	s.SetAutoChangeLocalPort(true)
	if !sdkcore.AutoChangeLocalPort() {
		t.Fatal("SetAutoChangeLocalPort")
	}
	s.SetAutoChangeLocalPort(false)
	if sdkcore.AutoChangeLocalPort() {
		t.Fatal("SetAutoChangeLocalPort(false)")
	}
	if got := s.ResolveListenPort("127.0.0.1", 10001); got != 0 {
		t.Fatalf("idle ResolveListenPort=%d want 0", got)
	}
	if got := s.ResolveUDPListenPort("127.0.0.1", 10001); got != 0 {
		t.Fatalf("idle ResolveUDPListenPort=%d want 0", got)
	}
}
