package geoipupdate

import (
	"testing"
	"time"
)

func TestShouldRunNowDaily(t *testing.T) {
	s := Settings{
		DBPath:      "/x.mmdb",
		LicenseKey:  "k",
		TimeLocal:   "04:00",
		Timezone:    "Asia/Shanghai",
		AutoEnabled: true,
	}
	loc, _ := time.LoadLocation("Asia/Shanghai")
	at := time.Date(2026, 1, 2, 4, 0, 30, 0, loc)
	if !ShouldRunNow(s, at, nil) {
		t.Fatal("due")
	}
	last := at.Add(-time.Hour)
	if ShouldRunNow(s, at, &last) {
		t.Fatal("already today")
	}
	yesterday := at.Add(-25 * time.Hour)
	if !ShouldRunNow(s, at, &yesterday) {
		t.Fatal("new day")
	}
	if ShouldRunNow(s, at.Add(2*time.Hour), nil) {
		t.Fatal("wrong hour")
	}
}