package databackup

import (
	"testing"
	"time"
)

func TestShouldRunNowAcceptsSecondsInTimeLocal(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 1, 2, 3, 0, 0, 0, loc)
	s := Settings{
		Enabled:       true,
		Directory:     "/var/lib/shield/backups",
		TimeLocal:     "03:00:00",
		RetentionDays: 7,
		Timezone:      "Asia/Shanghai",
	}
	if !ShouldRunNow(s, at) {
		t.Fatal("expected ShouldRunNow true for 03:00:00 at 03:00")
	}
}

func TestParseLocalHourMin(t *testing.T) {
	h, m, ok := parseLocalHourMin("03:00:00")
	if !ok || h != 3 || m != 0 {
		t.Fatalf("03:00:00: %d %d %v", h, m, ok)
	}
	_, _, ok = parseLocalHourMin("bad")
	if ok {
		t.Fatal("expected false for bad time")
	}
}