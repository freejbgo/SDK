package httpapi

import "testing"

func TestSessionDeviceKeyStable(t *testing.T) {
	a := sessionDeviceKey("windows", "203.0.113.8", "")
	b := sessionDeviceKey("windows", "203.0.113.8", "")
	if a != b || len(a) != 64 {
		t.Fatalf("key=%q", a)
	}
	if sessionDeviceKey("android", "203.0.113.8", "") == a {
		t.Fatal("platform should change key")
	}
	if sessionDeviceKey("windows", "203.0.113.8", "emu-1") == a {
		t.Fatal("deviceId should change key")
	}
}