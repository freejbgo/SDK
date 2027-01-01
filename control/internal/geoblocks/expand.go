// Package geoblocks expands Geo region codes to CIDR prefixes from MaxMind CSV blocks.
package geoblocks

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"shield/control/internal/ipaccess"
)

var (
	mu      sync.RWMutex
	dataDir string
	byISO   map[string][]string
	byCont  map[string][]string
)

// Reload reads GeoLite2-Country-Blocks-* and Locations CSV under dir (from geoipupdate).
func Reload(dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return fmt.Errorf("empty dir")
	}
	locPath := filepath.Join(dir, "GeoLite2-Country-Locations-en.csv")
	v4Path := filepath.Join(dir, "GeoLite2-Country-Blocks-IPv4.csv")
	v6Path := filepath.Join(dir, "GeoLite2-Country-Blocks-IPv6.csv")
	iso, cont, err := buildIndex(locPath, v4Path, v6Path)
	if err != nil {
		return err
	}
	mu.Lock()
	dataDir = dir
	byISO = iso
	byCont = cont
	mu.Unlock()
	return nil
}

// PrefixesForRegions returns CIDR prefixes for cont:/ct: codes (deduped).
func PrefixesForRegions(regions []string) ([]string, error) {
	mu.RLock()
	iso := byISO
	cont := byCont
	mu.RUnlock()
	if iso == nil {
		return nil, nil
	}
	seen := map[string]struct{}{}
	out := make([]string, 0)
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	for _, raw := range regions {
		code, err := ipaccess.NormalizeGeoRegion(raw)
		if err != nil {
			continue
		}
		lower := strings.ToLower(code)
		if strings.HasPrefix(lower, "ct:") {
			cc := strings.ToUpper(strings.TrimPrefix(lower, "ct:"))
			for _, p := range iso[cc] {
				add(p)
			}
		}
		if strings.HasPrefix(lower, "cont:") {
			cn := strings.ToUpper(strings.TrimPrefix(lower, "cont:"))
			for _, p := range cont[cn] {
				add(p)
			}
		}
	}
	return out, nil
}

func buildIndex(locPath, v4Path, v6Path string) (map[string][]string, map[string][]string, error) {
	geo, _, err := loadLocations(locPath)
	if err != nil {
		return nil, nil, err
	}
	iso := make(map[string][]string)
	cont := make(map[string][]string)
	appendBlocks := func(path string) error {
		f, err := os.Open(path)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		defer f.Close()
		r := csv.NewReader(f)
		if _, err := r.Read(); err != nil {
			return err
		}
		for {
			row, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil || len(row) < 2 {
				continue
			}
			network := strings.TrimSpace(row[0])
			gid := strings.TrimSpace(row[1])
			loc, ok := geo[gid]
			if !ok || loc.iso == "" {
				continue
			}
			iso[loc.iso] = append(iso[loc.iso], network)
			if loc.continent != "" {
				cont[loc.continent] = append(cont[loc.continent], network)
			}
		}
		return nil
	}
	if err := appendBlocks(v4Path); err != nil {
		return nil, nil, err
	}
	if err := appendBlocks(v6Path); err != nil {
		return nil, nil, err
	}
	return iso, cont, nil
}

type locRow struct {
	iso       string
	continent string
}

func loadLocations(path string) (map[string]locRow, map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]locRow{}, map[string]string{}, nil
		}
		return nil, nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	head, err := r.Read()
	if err != nil {
		return nil, nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimSpace(h)] = i
	}
	geo := make(map[string]locRow)
	isoCont := make(map[string]string)
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		get := func(name string) string {
			i, ok := col[name]
			if !ok || i >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[i])
		}
		gid := get("geoname_id")
		if gid == "" {
			continue
		}
		cc := strings.ToUpper(get("country_iso_code"))
		cn := strings.ToUpper(get("continent_code"))
		geo[gid] = locRow{iso: cc, continent: cn}
		if cc != "" && cn != "" {
			isoCont[cc] = cn
		}
	}
	return geo, isoCont, nil
}