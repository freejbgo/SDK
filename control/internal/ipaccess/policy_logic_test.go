package ipaccess

import "testing"

// Semantics: one mode per scope. match := IP entry OR geo region (GeoIP on control).
// open=allow all; blacklist=deny when match; whitelist=allow only when match.

func TestBlacklistDenyOnIPOrGeo(t *testing.T) {
	pol := Policy{
		Mode:       ModeBlacklist,
		GeoRegions: []string{"ct:US"},
	}
	if ok, _ := Allowed(pol, "198.51.100.1", ""); !ok {
		t.Fatal("no match")
	}
	if ok, _ := Allowed(pol, "198.51.100.1", "US"); ok {
		t.Fatal("geo hit denies")
	}
}

func TestWhitelistAllowOnIPOrGeo(t *testing.T) {
	pol := Policy{
		Mode:       ModeWhitelist,
		GeoRegions: []string{"ct:JP"},
	}
	if ok, _ := Allowed(pol, "203.0.113.1", ""); ok {
		t.Fatal("not listed")
	}
	if ok, _ := Allowed(pol, "203.0.113.1", "JP"); !ok {
		t.Fatal("geo allows")
	}
}

func TestWhitelistEmptyDeniesAll(t *testing.T) {
	pol := Policy{Mode: ModeWhitelist}
	if ok, _ := Allowed(pol, "203.0.113.1", ""); ok {
		t.Fatal("empty whitelist")
	}
}

func TestBlacklistEmptyAllowsAll(t *testing.T) {
	pol := Policy{Mode: ModeBlacklist}
	if ok, _ := Allowed(pol, "203.0.113.1", "CN"); !ok {
		t.Fatal("empty blacklist")
	}
}