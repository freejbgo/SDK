package geoipupdate

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Settings from environment (optional automatic MaxMind refresh).
type Settings struct {
	DBPath      string
	LicenseKey  string
	TimeLocal   string // HH:MM
	Timezone    string
	AutoEnabled bool
}

const defaultGeoDBPath = "/var/lib/shield/geoip/GeoLite2-Country.mmdb"

// LoadSettings reads SHIELD_GEOIP_* env. Auto update runs whenever serve starts (mirror by default).
func LoadSettings() Settings {
	db := strings.TrimSpace(os.Getenv("SHIELD_GEOIP_COUNTRY_DB"))
	if db == "" {
		db = defaultGeoDBPath
	}
	key := strings.TrimSpace(os.Getenv("SHIELD_GEOIP_LICENSE_KEY"))
	tz := strings.TrimSpace(os.Getenv("SHIELD_GEOIP_UPDATE_TZ"))
	if tz == "" {
		tz = "Asia/Shanghai"
	}
	at := strings.TrimSpace(os.Getenv("SHIELD_GEOIP_UPDATE_TIME"))
	if at == "" {
		at = "04:00"
	}
	return Settings{
		DBPath:      db,
		LicenseKey:  key,
		TimeLocal:   at,
		Timezone:    tz,
		AutoEnabled: db != "",
	}
}

// ShouldRunNow reports whether now is the configured daily minute in timezone.
func ShouldRunNow(s Settings, now time.Time, lastSuccess *time.Time) bool {
	if !s.AutoEnabled {
		return false
	}
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now = now.In(loc)
	parts := strings.Split(strings.TrimSpace(s.TimeLocal), ":")
	if len(parts) != 2 {
		return false
	}
	hour, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || hour < 0 || hour > 23 || min < 0 || min > 59 {
		return false
	}
	if now.Hour() != hour || now.Minute() != min {
		return false
	}
	if lastSuccess != nil {
		last := lastSuccess.In(loc)
		if last.Year() == now.Year() && last.YearDay() == now.YearDay() {
			return false
		}
	}
	return true
}