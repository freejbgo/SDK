package ipaccess

import (
	"net/netip"
	"testing"
)

func TestAllowedModes(t *testing.T) {
	p, _ := netip.ParsePrefix("203.0.113.0/24")
	prefixes := []netip.Prefix{p}
	ip := "203.0.113.10"
	if ok, _ := Allowed(ModeOpen, prefixes, ip); !ok {
		t.Fatal("open")
	}
	if ok, _ := Allowed(ModeBlacklist, prefixes, ip); ok {
		t.Fatal("blacklist hit")
	}
	if ok, _ := Allowed(ModeBlacklist, prefixes, "198.51.100.1"); !ok {
		t.Fatal("blacklist miss")
	}
	if ok, _ := Allowed(ModeWhitelist, prefixes, ip); !ok {
		t.Fatal("whitelist hit")
	}
	if ok, _ := Allowed(ModeWhitelist, prefixes, "198.51.100.1"); ok {
		t.Fatal("whitelist miss")
	}
}

func TestNormalizeCIDR(t *testing.T) {
	got, err := NormalizeCIDR("203.0.113.10")
	if err != nil || got != "203.0.113.10/32" {
		t.Fatalf("%q %v", got, err)
	}
	got, err = NormalizeCIDR("203.0.113.0/24")
	if err != nil || got != "203.0.113.0/24" {
		t.Fatalf("%q %v", got, err)
	}
}