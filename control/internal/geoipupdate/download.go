package geoipupdate

import (
	"context"
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxMindCountryEdition = "GeoLite2-Country"

// DownloadCountryMMDB fetches GeoLite2-Country and atomically replaces destPath.
func DownloadCountryMMDB(ctx context.Context, licenseKey, destPath string) error {
	licenseKey = strings.TrimSpace(licenseKey)
	if licenseKey == "" {
		return fmt.Errorf("geoip license key required")
	}
	destPath = strings.TrimSpace(destPath)
	if destPath == "" {
		return fmt.Errorf("geoip db path required")
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	dlURL := "https://download.maxmind.com/app/geoip_download?edition_id=" + url.QueryEscape(maxMindCountryEdition) +
		"&license_key=" + url.QueryEscape(licenseKey) +
		"&suffix=tar.gz"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dlURL, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("maxmind download status %d", resp.StatusCode)
	}
	tmpTar, err := os.CreateTemp(filepath.Dir(destPath), "GeoLite2-*.tar.gz")
	if err != nil {
		return err
	}
	tarPath := tmpTar.Name()
	defer func() {
		_ = tmpTar.Close()
		_ = os.Remove(tarPath)
	}()
	if _, err := io.Copy(tmpTar, resp.Body); err != nil {
		return err
	}
	if err := tmpTar.Close(); err != nil {
		return err
	}
	mmdb, err := extractCountryMMDB(tarPath)
	if err != nil {
		return err
	}
	tmpDB := destPath + ".tmp"
	if err := os.WriteFile(tmpDB, mmdb, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpDB, destPath)
}

func extractCountryMMDB(tarGzPath string) ([]byte, error) {
	f, err := os.Open(tarGzPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		name := hdr.Name
		if !strings.HasSuffix(name, "GeoLite2-Country.mmdb") {
			continue
		}
		return io.ReadAll(io.LimitReader(tr, 1<<30))
	}
	return nil, fmt.Errorf("GeoLite2-Country.mmdb not found in archive")
}