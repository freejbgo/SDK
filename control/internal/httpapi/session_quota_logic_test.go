package httpapi

import "testing"

func TestSessionQuotaDecisionAllows(t *testing.T) {
	cases := []struct {
		name   string
		d      sessionQuotaDecision
		allow  bool
	}{
		{
			"concurrency blocks new",
			sessionQuotaDecision{activeCount: 1, distinctDevices: 1, replacedSameDevice: false, deviceLimit: 10, concurrencyLimit: 1},
			false,
		},
		{
			"same device refresh at concurrency",
			sessionQuotaDecision{activeCount: 1, distinctDevices: 1, replacedSameDevice: true, deviceLimit: 1, concurrencyLimit: 1},
			true,
		},
		{
			"device limit new ip",
			sessionQuotaDecision{activeCount: 2, distinctDevices: 2, replacedSameDevice: false, deviceLimit: 2, concurrencyLimit: 10},
			false,
		},
		{
			"room for third concurrent different device",
			sessionQuotaDecision{activeCount: 1, distinctDevices: 1, replacedSameDevice: false, deviceLimit: 5, concurrencyLimit: 5},
			true,
		},
	}
	for _, tc := range cases {
		got := tc.d.allowsInsert()
		if got != tc.allow {
			t.Fatalf("%s: got %v want %v %+v", tc.name, got, tc.allow, tc.d)
		}
	}
}