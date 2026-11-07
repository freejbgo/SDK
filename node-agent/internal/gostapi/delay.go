package gostapi

import (
	"os"
	"strconv"
	"sync/atomic"
	"time"
)

var alignGetCallCount atomic.Uint32

// ResetAlignGetCallCountForTest resets per-alignment GET counting (tests only).
func ResetAlignGetCallCountForTest() {
	alignGetCallCount.Store(0)
}

func maybeDelayGetServices(n uint32) {
	on := os.Getenv("SHIELD_GOST_DELAY_GET_ON")
	if on == "" {
		return
	}
	want, err := strconv.ParseUint(on, 10, 32)
	if err != nil || n != uint32(want) {
		return
	}
	msRaw := os.Getenv("SHIELD_GOST_DELAY_GET_MS")
	if msRaw == "" {
		return
	}
	ms, err := strconv.Atoi(msRaw)
	if err != nil || ms <= 0 {
		return
	}
	<-time.After(time.Duration(ms) * time.Millisecond)
}
