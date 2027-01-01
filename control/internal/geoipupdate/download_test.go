package geoipupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractCountryMMDB(t *testing.T) {
	dir := t.TempDir()
	tarPath := filepath.Join(dir, "pkg.tar.gz")
	var body bytes.Buffer
	gzw := gzip.NewWriter(&body)
	tw := tar.NewWriter(gzw)
	payload := []byte("fake-mmdb")
	hdr := &tar.Header{
		Name: "GeoLite2-Country_20260101/GeoLite2-Country.mmdb",
		Mode: 0o644,
		Size: int64(len(payload)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tarPath, body.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := readGeoLite2Tar(tarPath)
	if err != nil || string(files["GeoLite2-Country.mmdb"]) != "fake-mmdb" {
		t.Fatalf("%v %v", files, err)
	}
	dest := filepath.Join(dir, "out", "GeoLite2-Country.mmdb")
	_ = context.Background()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	tmp := dest + ".tmp"
	if err := os.WriteFile(tmp, files["GeoLite2-Country.mmdb"], 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, dest); err != nil {
		t.Fatal(err)
	}
}