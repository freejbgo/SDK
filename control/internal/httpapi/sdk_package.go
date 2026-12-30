package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"shield/control/internal/sessionurl"
)

const defaultSDKPackagePath = "/usr/share/shield/sdk/shield-sdk.zip"

type sdkPackageMeta struct {
	Version   string `json:"version"`
	Filename  string `json:"filename"`
	Sha256    string `json:"sha256"`
	SizeBytes int64  `json:"sizeBytes"`
}

type sdkPackageInfoResponse struct {
	sdkPackageMeta
	SessionURL string `json:"sessionUrl,omitempty"`
	APIHost    string `json:"apiHost,omitempty"`
}

func sdkPackagePath() string {
	if p := strings.TrimSpace(os.Getenv("SDK_PACKAGE_PATH")); p != "" {
		return p
	}
	return defaultSDKPackagePath
}

func sdkPackageMetaPath(zipPath string) string {
	return filepath.Join(filepath.Dir(zipPath), "shield-sdk.json")
}

func readSDKPackageMeta(zipPath string) (sdkPackageMeta, error) {
	metaPath := sdkPackageMetaPath(zipPath)
	raw, err := os.ReadFile(metaPath)
	if err != nil {
		return sdkPackageMeta{}, err
	}
	var meta sdkPackageMeta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return sdkPackageMeta{}, err
	}
	if meta.Filename == "" {
		meta.Filename = filepath.Base(zipPath)
	}
	if meta.SizeBytes == 0 {
		st, err := os.Stat(zipPath)
		if err != nil {
			return sdkPackageMeta{}, err
		}
		meta.SizeBytes = st.Size()
	}
	return meta, nil
}

func handleGetSDKPackageInfo(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := requireConsoleUser(w, r, rdb); !ok {
			return
		}
		zipPath := sdkPackagePath()
		if _, err := os.Stat(zipPath); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				writeJSONError(w, http.StatusNotFound, "sdk_not_found", "sdk package not available")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "sdk_read_failed", "sdk package unavailable")
			return
		}
		meta, err := readSDKPackageMeta(zipPath)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "sdk_meta_failed", "sdk package metadata unavailable")
			return
		}
		out := sdkPackageInfoResponse{sdkPackageMeta: meta}
		if consoleURL, err := loadConsolePublicURL(context.Background(), pool); err == nil && consoleURL != "" {
			out.SessionURL = sessionURLForConsolePublic(consoleURL)
			out.APIHost, _ = sessionurl.APIHostFromConsolePublicURL(consoleURL)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(out)
	}
}

func handleGetSDKPackage(rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := requireConsoleUser(w, r, rdb); !ok {
			return
		}
		zipPath := sdkPackagePath()
		f, err := os.Open(zipPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				writeJSONError(w, http.StatusNotFound, "sdk_not_found", "sdk package not available")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "sdk_read_failed", "sdk package unavailable")
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "sdk_read_failed", "sdk package unavailable")
			return
		}
		filename := "shield-sdk.zip"
		if meta, metaErr := readSDKPackageMeta(zipPath); metaErr == nil && meta.Filename != "" {
			filename = meta.Filename
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
		http.ServeContent(w, r, filename, st.ModTime(), f)
	}
}