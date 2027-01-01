package ipaccess

import (
	"net/netip"
	"testing"
)

func TestAllowedModes(t *testing.T) {
	p, _ := netip.ParsePrefix("203.0.113.0/24")
	pol := Policy{
		Mode:     ModeBlacklist,
		Prefixes: []netip.Prefix{p},
	}
	ip := "203.0.113.10"
	if ok, _ := Allowed(Policy{Mode: ModeOpen}, ip, ""); !ok {
		t.Fatal("open")
	}
	pol.Mode = ModeBlacklist
	if ok, _ := Allowed(pol, ip, ""); ok {
		t.Fatal("blacklist hit")
	}
	if ok, _ := Allowed(pol, "198.51.100.1", ""); !ok {
		t.Fatal("blacklist miss")
	}
	pol.Mode = ModeWhitelist
	if ok, _ := Allowed(pol, ip, ""); !ok {
		t.Fatal("whitelist hit")
	}
	if ok, _ := Allowed(pol, "198.51.100.1", ""); ok {
		t.Fatal("whitelist miss")
	}
}

func TestNormalizeEntryCIDRAndHost(t *testing.T) {
	got, err := NormalizeEntry("203.0.113.10")
	if err != nil || got != "203.0.113.10/32" {
		t.Fatalf("%q %v", got, err)
	}
	got, err = NormalizeEntry("203.0.113.0/24")
	if err != nil || got != "203.0.113.0/24" {
		t.Fatalf("%q %v", got, err)
	}
	got, err = NormalizeEntry("2001:db8::1")
	if err != nil || got != "2001:db8::1/128" {
		t.Fatalf("%q %v", got, err)
	}
	got, err = NormalizeEntry("2001:db8::/32")
	if err != nil || got != "2001:db8::/32" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestNormalizeEntryRange(t *testing.T) {
	got, err := NormalizeEntry("203.0.113.4-203.0.113.40")
	if err != nil || got != "203.0.113.4-203.0.113.40" {
		t.Fatalf("%q %v", got, err)
	}
	pol, err := BuildPolicy(ModeWhitelist, []string{got}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := Allowed(pol, "203.0.113.10", ""); !ok {
		t.Fatal("in range")
	}
	if ok, _ := Allowed(pol, "203.0.113.100", ""); ok {
		t.Fatal("out of range")
	}
	got, err = NormalizeEntry("2001:db8::10-2001:db8::20")
	if err != nil || got != "2001:db8::10-2001:db8::20" {
		t.Fatalf("%q %v", got, err)
	}
}

func TestBuildPolicyRoundTrip(t *testing.T) {
	entries := []string{"10.0.0.0/8", "203.0.113.5-203.0.113.9", "2001:db8::/48"}
	pol, err := BuildPolicy(ModeWhitelist, entries, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(pol.Prefixes) != 2 || len(pol.Ranges) != 1 {
		t.Fatalf("prefixes=%d ranges=%d", len(pol.Prefixes), len(pol.Ranges))
	}
}