package geoblocks

import (
	"shield/control/internal/ipaccess"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ReloadSapics indexes sapics-country-ipv4/ipv6.csv (start,end,CC) from mirror downloads.
func ReloadSapics(dir string) error {
	dir = strings.TrimSpace(dir)
	v4 := filepath.Join(dir, "sapics-country-ipv4.csv")
	v6 := filepath.Join(dir, "sapics-country-ipv6.csv")
	iso := make(map[string][]string)
	cont := make(map[string][]string)
	load := func(path string) error {
		f, err := os.Open(path)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		defer f.Close()
		r := csv.NewReader(f)
		for {
			row, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil || len(row) < 3 {
				continue
			}
			start := strings.TrimSpace(row[0])
			end := strings.TrimSpace(row[1])
			cc := strings.ToUpper(strings.TrimSpace(row[2]))
			if len(cc) != 2 || start == "" || end == "" {
				continue
			}
			entry := start + "-" + end
			iso[cc] = append(iso[cc], entry)
			if cn, ok := ipaccess.ContinentOfCountry(cc); ok {
				cont[cn] = append(cont[cn], entry)
			}
		}
		return nil
	}
	if err := load(v4); err != nil {
		return err
	}
	if err := load(v6); err != nil {
		return err
	}
	if len(iso) == 0 {
		return fmt.Errorf("no sapics country data")
	}
	mu.Lock()
	byISO = iso
	byCont = cont
	mu.Unlock()
	return nil
}