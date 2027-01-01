// Package geoip resolves client IPs to ISO country codes (optional MaxMind DB).
package geoip

import (
	"net/netip"
	"os"
	"strings"
	"sync"

	"github.com/oschwald/maxminddb-golang"
)

// countryRecord matches GeoLite2-Country country field.
type countryRecord struct {
	Country struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"country"`
	RegisteredCountry struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"registered_country"`
}

var (
	mu     sync.RWMutex
	reader *maxminddb.Reader
	lookup func(ip netip.Addr) (string, bool)
)

func init() {
	lookup = lookupMaxMind
	path := strings.TrimSpace(os.Getenv("SHIELD_GEOIP_COUNTRY_DB"))
	if path != "" {
		_ = Open(path)
	}
}

// Open loads a GeoIP Country MMDB from path.
func Open(path string) error {
	mu.Lock()
	defer mu.Unlock()
	if reader != nil {
		_ = reader.Close()
		reader = nil
	}
	r, err := maxminddb.Open(path)
	if err != nil {
		return err
	}
	reader = r
	return nil
}

// SetLookupForTest replaces the lookup implementation until the returned cleanup runs.
func SetLookupForTest(fn func(ip netip.Addr) (string, bool)) func() {
	mu.Lock()
	prev := lookup
	lookup = fn
	mu.Unlock()
	return func() {
		mu.Lock()
		lookup = prev
		mu.Unlock()
	}
}

// CountryISO returns ISO 3166-1 alpha-2 for ip, or ("", false).
func CountryISO(ip string) (string, bool) {
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil || !addr.IsValid() {
		return "", false
	}
	addr = addr.Unmap()
	mu.RLock()
	fn := lookup
	mu.RUnlock()
	return fn(addr)
}

func lookupMaxMind(ip netip.Addr) (string, bool) {
	mu.RLock()
	r := reader
	mu.RUnlock()
	if r == nil {
		return "", false
	}
	var rec countryRecord
	if err := r.Lookup(ip.AsSlice(), &rec); err != nil {
		return "", false
	}
	iso := strings.ToUpper(strings.TrimSpace(rec.Country.ISOCode))
	if iso == "" {
		iso = strings.ToUpper(strings.TrimSpace(rec.RegisteredCountry.ISOCode))
	}
	if len(iso) != 2 {
		return "", false
	}
	return iso, true
}