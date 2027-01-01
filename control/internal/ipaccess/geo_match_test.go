package ipaccess

import "testing"

func TestMatchGeoRegionCountry(t *testing.T) {
	if !MatchGeoRegion([]string{"ct:HK"}, "HK") {
		t.Fatal("hk")
	}
	if MatchGeoRegion([]string{"ct:HK"}, "CN") {
		t.Fatal("cn not hk")
	}
}

func TestMatchGeoRegionContinent(t *testing.T) {
	if !MatchGeoRegion([]string{"cont:AS"}, "TW") {
		t.Fatal("tw in asia")
	}
	if MatchGeoRegion([]string{"cont:EU"}, "TW") {
		t.Fatal("tw not eu")
	}
}

func TestNormalizeGeoRegion(t *testing.T) {
	got, err := NormalizeGeoRegion("ct:hk")
	if err != nil || got != "ct:HK" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := NormalizeGeoRegion("ct:ZZ"); err == nil {
		t.Fatal("invalid")
	}
}

func TestAllowedGeoWhitelist(t *testing.T) {
	pol := Policy{
		Mode:       ModeWhitelist,
		GeoRegions: []string{"ct:CN"},
	}
	if ok, _ := Allowed(pol, "198.51.100.1", "CN"); !ok {
		t.Fatal("cn allowed")
	}
	if ok, _ := Allowed(pol, "198.51.100.1", "US"); ok {
		t.Fatal("us denied")
	}
}