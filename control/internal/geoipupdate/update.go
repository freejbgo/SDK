package geoipupdate

import (
	"context"
	"strings"
)

// Update refreshes GeoIP files: MaxMind official when license key is set, else public mirror.
func Update(ctx context.Context, s Settings) error {
	if strings.TrimSpace(s.LicenseKey) != "" {
		return DownloadCountryMMDB(ctx, s.LicenseKey, s.DBPath)
	}
	return DownloadMirrorBundle(ctx, s.DBPath)
}