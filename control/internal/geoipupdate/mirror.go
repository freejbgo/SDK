package geoipupdate

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Public mirror bundle (no MaxMind account). Updated upstream; we refresh daily at 04:00.
const (
	mirrorCountryMMDB = "https://github.com/P3TERX/GeoLite.mmdb/raw/download/GeoLite2-Country.mmdb"
	mirrorSapicsV4    = "https://raw.githubusercontent.com/sapics/ip-location-db/main/geolite2-country/geolite2-country-ipv4.csv"
	mirrorSapicsV6    = "https://raw.githubusercontent.com/sapics/ip-location-db/main/geolite2-country/geolite2-country-ipv6.csv"
)

// DownloadMirrorBundle fetches MMDB + country range CSV without a license key.
func DownloadMirrorBundle(ctx context.Context, destMMDB string) error {
	destMMDB = strings.TrimSpace(destMMDB)
	if destMMDB == "" {
		return fmt.Errorf("geoip db path required")
	}
	dir := filepath.Dir(destMMDB)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	client := &http.Client{Timeout: 15 * time.Minute}
	if err := downloadFile(ctx, client, mirrorCountryMMDB, destMMDB); err != nil {
		return fmt.Errorf("mirror mmdb: %w", err)
	}
	if err := downloadFile(ctx, client, mirrorSapicsV4, filepath.Join(dir, "sapics-country-ipv4.csv")); err != nil {
		return fmt.Errorf("mirror csv v4: %w", err)
	}
	if err := downloadFile(ctx, client, mirrorSapicsV6, filepath.Join(dir, "sapics-country-ipv6.csv")); err != nil {
		return fmt.Errorf("mirror csv v6: %w", err)
	}
	return nil
}

func downloadFile(ctx context.Context, client *http.Client, url, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http %d", resp.StatusCode)
	}
	tmp := dest + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, resp.Body)
	closeErr := f.Close()
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	return os.Rename(tmp, dest)
}