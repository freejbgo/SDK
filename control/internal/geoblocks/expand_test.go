package geoblocks

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrefixesForRegions(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "GeoLite2-Country-Locations-en.csv"), []byte(`geoname_id,locale_code,continent_code,continent_name,country_iso_code,country_name,is_in_european_union
1,en,AS,Asia,CN,China,0
2,en,AS,Asia,HK,Hong Kong,0
`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "GeoLite2-Country-Blocks-IPv4.csv"), []byte(`network,geoname_id,registered_country_geoname_id,represented_country_geoname_id,is_anonymous_proxy,is_satellite_provider,postal_code,latitude,longitude,accuracy_radius,is_anycast
1.2.3.0/24,1,,,,,,,,,
5.6.7.0/24,2,,,,,,,,,
`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "GeoLite2-Country-Blocks-IPv6.csv"), []byte(`network,geoname_id,registered_country_geoname_id,represented_country_geoname_id,is_anonymous_proxy,is_satellite_provider,postal_code,latitude,longitude,accuracy_radius,is_anycast
`), 0o644)
	if err := Reload(dir); err != nil {
		t.Fatal(err)
	}
	got, err := PrefixesForRegions([]string{"ct:HK"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "5.6.7.0/24" {
		t.Fatalf("%v", got)
	}
	got, _ = PrefixesForRegions([]string{"cont:AS"})
	if len(got) != 2 {
		t.Fatalf("continent %v", got)
	}
}