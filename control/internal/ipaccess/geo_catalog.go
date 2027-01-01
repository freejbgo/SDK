package ipaccess

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed geo_catalog.json
var geoCatalogJSON []byte

type geoCatalogFile struct {
	Continents []struct {
		Code      string   `json:"code"`
		Countries []string `json:"countries"`
	} `json:"continents"`
}

var (
	geoContinentCountries map[string]map[string]struct{}
	countryToContinent    map[string]string
	validRegionCodes      map[string]struct{}
)

func init() {
	var f geoCatalogFile
	if err := json.Unmarshal(geoCatalogJSON, &f); err != nil {
		panic(err)
	}
	geoContinentCountries = make(map[string]map[string]struct{}, len(f.Continents))
	countryToContinent = make(map[string]string)
	validRegionCodes = make(map[string]struct{})
	for _, cont := range f.Continents {
		contCode := strings.ToUpper(strings.TrimSpace(cont.Code))
		if contCode == "" {
			continue
		}
		validRegionCodes["cont:"+contCode] = struct{}{}
		set := make(map[string]struct{}, len(cont.Countries))
		for _, c := range cont.Countries {
			cc := strings.ToUpper(strings.TrimSpace(c))
			if len(cc) != 2 {
				continue
			}
			set[cc] = struct{}{}
			countryToContinent[cc] = contCode
			validRegionCodes["ct:"+cc] = struct{}{}
		}
		geoContinentCountries[contCode] = set
	}
}

// GeoCatalog returns continent/country tree for operator UI.
func GeoCatalog() []GeoContinent {
	var f geoCatalogFile
	_ = json.Unmarshal(geoCatalogJSON, &f)
	out := make([]GeoContinent, 0, len(f.Continents))
	for _, cont := range f.Continents {
		cc := strings.ToUpper(cont.Code)
		countries := make([]GeoCountry, 0, len(cont.Countries))
		for _, c := range cont.Countries {
			iso := strings.ToUpper(strings.TrimSpace(c))
			if len(iso) != 2 {
				continue
			}
			countries = append(countries, GeoCountry{
				Code:       iso,
				RegionCode: "ct:" + iso,
			})
		}
		out = append(out, GeoContinent{
			Code:       cc,
			RegionCode: "cont:" + cc,
			Countries:  countries,
		})
	}
	return out
}

// GeoContinent is one continent with ISO countries (HK/MO/TW listed separately from CN).
type GeoContinent struct {
	Code       string       `json:"code"`
	RegionCode string       `json:"regionCode"`
	Countries  []GeoCountry `json:"countries"`
}

// GeoCountry is one selectable ISO 3166-1 alpha-2 region.
type GeoCountry struct {
	Code       string `json:"code"`
	RegionCode string `json:"regionCode"`
}

// NormalizeGeoRegion validates cont:XX or ct:XX (canonical cont:/ct: + uppercase ISO).
func NormalizeGeoRegion(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	lower := strings.ToLower(s)
	var kind, iso string
	switch {
	case strings.HasPrefix(lower, "cont:"):
		kind = "cont"
		iso = strings.ToUpper(strings.TrimPrefix(lower, "cont:"))
	case strings.HasPrefix(lower, "ct:"):
		kind = "ct"
		iso = strings.ToUpper(strings.TrimPrefix(lower, "ct:"))
	default:
		return "", fmt.Errorf("invalid geo region")
	}
	if len(iso) != 2 {
		return "", fmt.Errorf("invalid geo region")
	}
	norm := kind + ":" + iso
	if _, ok := validRegionCodes[norm]; !ok {
		return "", fmt.Errorf("invalid geo region")
	}
	return norm, nil
}

// ContinentOfCountry returns continent code (AF, AS, …) for ISO 3166-1 alpha-2.
func ContinentOfCountry(countryISO string) (string, bool) {
	countryISO = strings.ToUpper(strings.TrimSpace(countryISO))
	if len(countryISO) != 2 {
		return "", false
	}
	c, ok := countryToContinent[countryISO]
	return c, ok
}

// MatchGeoRegion reports whether countryISO matches any selected region code.
func MatchGeoRegion(selected []string, countryISO string) bool {
	countryISO = strings.ToUpper(strings.TrimSpace(countryISO))
	if countryISO == "" || len(countryISO) != 2 {
		return false
	}
	cont, hasCont := countryToContinent[countryISO]
	for _, raw := range selected {
		lower := strings.ToLower(strings.TrimSpace(raw))
		if strings.HasPrefix(lower, "ct:") {
			if strings.ToUpper(strings.TrimPrefix(lower, "ct:")) == countryISO {
				return true
			}
		}
		if hasCont && strings.HasPrefix(lower, "cont:") {
			if strings.ToUpper(strings.TrimPrefix(lower, "cont:")) == cont {
				return true
			}
		}
	}
	return false
}