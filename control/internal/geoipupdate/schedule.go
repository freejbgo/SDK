package geoipupdate

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"shield/control/internal/geoblocks"
	"shield/control/internal/geoip"
)

// Start enables env-configured daily MaxMind refresh and reloads the reader after each success.
func Start(ctx context.Context, rdb *redis.Client) {
	s := LoadSettings()
	if !s.AutoEnabled {
		return
	}
	if err := geoip.Open(s.DBPath); err != nil {
		log.Printf("geoip: open %q: %v", s.DBPath, err)
	}
	if err := geoblocks.Reload(filepath.Dir(s.DBPath)); err != nil {
		log.Printf("geoblocks: %v", err)
	}
	if _, err := os.Stat(s.DBPath); os.IsNotExist(err) {
		go bootstrapDownload(ctx, s)
	}
	go func() {
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		var lastSuccess *time.Time
		var mu sync.Mutex
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-tick.C:
				mu.Lock()
				ls := lastSuccess
				mu.Unlock()
				if !ShouldRunNow(s, now, ls) {
					continue
				}
				lockKey := "geoipupdate:lock"
				ok, err := rdb.SetNX(ctx, lockKey, "1", 15*time.Minute).Result()
				if err != nil || !ok {
					continue
				}
				runCtx, cancel := context.WithTimeout(ctx, 12*time.Minute)
				err = DownloadCountryMMDB(runCtx, s.LicenseKey, s.DBPath)
				cancel()
				_ = rdb.Del(ctx, lockKey)
				if err != nil {
					log.Printf("geoip update: %v", err)
					continue
				}
				if err := geoip.Open(s.DBPath); err != nil {
					log.Printf("geoip reload: %v", err)
					continue
				}
				if err := geoblocks.Reload(filepath.Dir(s.DBPath)); err != nil {
					log.Printf("geoblocks reload: %v", err)
				}
				t := now.UTC()
				mu.Lock()
				lastSuccess = &t
				mu.Unlock()
				log.Printf("geoip update: ok %s", s.DBPath)
			}
		}
	}()
}

func bootstrapDownload(ctx context.Context, s Settings) {
	runCtx, cancel := context.WithTimeout(ctx, 12*time.Minute)
	defer cancel()
	if err := DownloadCountryMMDB(runCtx, s.LicenseKey, s.DBPath); err != nil {
		log.Printf("geoip bootstrap download: %v", err)
		return
	}
	if err := geoip.Open(s.DBPath); err != nil {
		log.Printf("geoip bootstrap reload: %v", err)
		return
	}
	_ = geoblocks.Reload(filepath.Dir(s.DBPath))
	log.Printf("geoip bootstrap: ok %s", s.DBPath)
}

// RunOnce downloads and reloads; for `control geoip-update` or tests.
func RunOnce(ctx context.Context) error {
	s := LoadSettings()
	if s.DBPath == "" || s.LicenseKey == "" {
		return nil
	}
	if err := DownloadCountryMMDB(ctx, s.LicenseKey, s.DBPath); err != nil {
		return err
	}
	if err := geoip.Open(s.DBPath); err != nil {
		return err
	}
	return geoblocks.Reload(filepath.Dir(s.DBPath))
}