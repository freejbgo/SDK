package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"shield/control/internal/sessionurl"
)

type sdkRepackResponse struct {
	SessionURL string `json:"sessionUrl"`
	APIHost    string `json:"apiHost"`
	Message    string `json:"message"`
}

func loadConsolePublicURL(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	var raw string
	err := pool.QueryRow(ctx, `SELECT console_public_url FROM system_settings WHERE id = 1`).Scan(&raw)
	return strings.TrimSpace(raw), err
}

func installRootForRepack() string {
	if p := strings.TrimSpace(os.Getenv("SHIELD_INSTALL_ROOT")); p != "" {
		return p
	}
	return "/shield-install"
}

func dockerSockAvailable() bool {
	_, err := os.Stat("/var/run/docker.sock")
	return err == nil
}

func runSDKPCRepack(ctx context.Context, sessionURL string) error {
	root := installRootForRepack()
	script := filepath.Join(root, "scripts/repack-sdk-pc-sessionurl.sh")
	if _, err := os.Stat(script); err != nil {
		return fmt.Errorf("repack script missing under %s (set SHIELD_INSTALL_ROOT to install tree): %w", root, err)
	}
	zipPath := sdkPackagePath()
	if st, err := os.Stat(zipPath); err != nil || st.Size() == 0 {
		return fmt.Errorf("sdk zip missing or empty at %s", zipPath)
	}
	if !dockerSockAvailable() {
		return errors.New("docker socket not available on control container (compose needs /var/run/docker.sock)")
	}
	hostRoot := strings.TrimSpace(os.Getenv("SHIELD_HOST_INSTALL_ROOT"))
	hostSDKOut := strings.TrimSpace(os.Getenv("SHIELD_HOST_SDK_OUT_DIR"))
	if hostRoot == "" || hostSDKOut == "" {
		return errors.New("control missing SHIELD_HOST_INSTALL_ROOT or SHIELD_HOST_SDK_OUT_DIR — run scripts/upgrade-control-source.sh on the host and recreate control (compose up --build)")
	}
	cmd := exec.CommandContext(ctx, "sh", script, sessionURL)
	cmd.Dir = root
	cmdEnv := []string{
		"SHIELD_SDK_SESSION_URL=" + sessionURL,
		"SHIELD_INSTALL_ROOT=" + root,
		"SHIELD_SDK_PACKAGE_PATH=" + zipPath,
		"SHIELD_SDK_JSON_PATH=" + filepath.Join(filepath.Dir(zipPath), "shield-sdk.json"),
	}
	cmdEnv = append(cmdEnv,
		"SHIELD_HOST_INSTALL_ROOT="+hostRoot,
		"SHIELD_HOST_SDK_OUT_DIR="+hostSDKOut,
	)
	cmd.Env = append(os.Environ(), cmdEnv...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return errors.New(strings.TrimSpace(string(out)))
	}
	return nil
}

func handlePostOperatorSDKRepack(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}
		consoleURL, err := loadConsolePublicURL(r.Context(), pool)
		if err != nil || consoleURL == "" {
			writeJSONError(w, http.StatusBadRequest, "console_url_missing", "set console public URL in operator settings first")
			return
		}
		sessionURL, err := sessionurl.SessionURLFromConsolePublicURL(consoleURL)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "session_url_invalid", err.Error())
			return
		}
		apiHost, _ := sessionurl.APIHostFromConsolePublicURL(consoleURL)

		extendControlWriteDeadline(w, 30*time.Minute)

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
		defer cancel()
		if err := runSDKPCRepack(ctx, sessionURL); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "sdk_repack_failed", err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(sdkRepackResponse{
			SessionURL: sessionURL,
			APIHost:    apiHost,
			Message:    "shield-sdk.zip on this server was replaced in place; console download serves the new PC SessionURL",
		})
	}
}

func sessionURLForConsolePublic(consoleURL string) string {
	s, err := sessionurl.SessionURLFromConsolePublicURL(consoleURL)
	if err != nil {
		return ""
	}
	return s
}