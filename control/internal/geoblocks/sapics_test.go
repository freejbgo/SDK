package geoblocks

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReloadSapics(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "sapics-country-ipv4.csv"), []byte(`1.0.1.0,1.0.3.255,HK
5.6.7.0,5.6.7.255,CN
`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "sapics-country-ipv6.csv"), []byte(`2001:db8::,2001:db8:ffff::,TW
`), 0o644)
	if err := ReloadSapics(dir); err != nil {
		t.Fatal(err)
	}
	got, _ := PrefixesForRegions([]string{"ct:HK"})
	if len(got) != 1 || got[0] != "1.0.1.0-1.0.3.255" {
		t.Fatalf("%v", got)
	}
}