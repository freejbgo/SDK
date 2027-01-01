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
	return installGeoLite2Tar(tarPath, destPath)
}

func installGeoLite2Tar(tarGzPath, destMMDB string) error {
	dir := filepath.Dir(destMMDB)
	files, err := readGeoLite2Tar(tarGzPath)
	if err != nil {
		return err
	}
	for name, content := range files {
		var dest string
		switch {
		case strings.HasSuffix(name, "GeoLite2-Country.mmdb"):
			dest = destMMDB
		case strings.HasSuffix(name, "GeoLite2-Country-Blocks-IPv4.csv"):
			dest = filepath.Join(dir, "GeoLite2-Country-Blocks-IPv4.csv")
		case strings.HasSuffix(name, "GeoLite2-Country-Blocks-IPv6.csv"):
			dest = filepath.Join(dir, "GeoLite2-Country-Blocks-IPv6.csv")
		case strings.HasSuffix(name, "GeoLite2-Country-Locations-en.csv"):
			dest = filepath.Join(dir, "GeoLite2-Country-Locations-en.csv")
		default:
			continue
		}
		tmp := dest + ".tmp"
		if err := os.WriteFile(tmp, content, 0o644); err != nil {
			return err
		}
		if err := os.Rename(tmp, dest); err != nil {
			return err
		}
	}
	if _, err := os.Stat(destMMDB); err != nil {
		return fmt.Errorf("GeoLite2-Country.mmdb not installed")
	}
	return nil
}

func readGeoLite2Tar(tarGzPath string) (map[string][]byte, error) {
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
	out := make(map[string][]byte)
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
		base := filepath.Base(hdr.Name)
		switch base {
		case "GeoLite2-Country.mmdb", "GeoLite2-Country-Blocks-IPv4.csv",
			"GeoLite2-Country-Blocks-IPv6.csv", "GeoLite2-Country-Locations-en.csv":
			b, err := io.ReadAll(io.LimitReader(tr, 1<<30))
			if err != nil {
				return nil, err
			}
			out[base] = b
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no GeoLite2-Country files in archive")
	}
	return out, nil
}