package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/instancekey"
)

var allowedSessionPlatforms = map[string]struct{}{
	"windows": {},
	"android": {},
	"ios":     {},
}

func handlePostSession(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !enforceIPRateLimit(w, r, rdb, "session", rateLimitMaxSessionPOST) {
			return
		}

		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}

		var raw map[string]json.RawMessage
		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		if err := dec.Decode(&raw); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if dec.More() {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		if err := validateSessionKnownFields(raw); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		instanceRaw, hasInstance := raw["instanceId"]
		keyRaw, hasKey := raw["key"]
		keyEmpty := !hasKey || string(keyRaw) == "null"
		var keyPlain string
		if hasKey && !keyEmpty {
			if err := json.Unmarshal(keyRaw, &keyPlain); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			keyEmpty = keyPlain == ""
		}

		if keyEmpty {
			if err := validateSessionInstanceIDField(instanceRaw, hasInstance); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			writeSessionBootstrapCode(w, 170)
			return
		}

		if err := validateSessionShapeBeforeKeyLookup(instanceRaw, hasInstance, raw); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		instanceID, err := parseSessionInstanceID(instanceRaw)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		ctx := r.Context()
		keyOK, err := sessionInstanceKeyMatches(ctx, pool, instanceID, keyPlain)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !keyOK {
			writeSessionBootstrapCode(w, 170)
			return
		}

		var status string
		var expireOK bool
		if err := pool.QueryRow(ctx, `
			SELECT status, expire_at > now() FROM instances WHERE id = $1
		`, instanceID).Scan(&status, &expireOK); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeSessionBootstrapCode(w, 170)
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if status != "active" || !expireOK {
			writeSessionBootstrapCode(w, 170)
			return
		}

		if ok, err := sessionIPAccessAllowedForInstance(ctx, pool, instanceID, sessionClientIP(r)); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		} else if !ok {
			writeJSONError(w, http.StatusForbidden, "ip_not_allowed", "ip not allowed")
			return
		}

		platform, deviceID, err := parseSessionDeviceFields(raw)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		deviceKey := sessionDeviceKey(platform, sessionClientIP(r), deviceID)

		quotaOK, err := sessionQuotaAllowsNew(ctx, pool, instanceID, deviceKey)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !quotaOK {
			writeSessionBootstrapCode(w, 0)
			return
		}

		// P561+ issues certificates with code 150 when nodes are ready; otherwise code 0.
		success, err := trySessionBootstrap150(ctx, pool, r, instanceID, platform, deviceKey)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if success == nil {
			writeSessionBootstrapCode(w, 0)
			return
		}
		writeSessionBootstrap150(w, success)
	}
}

func writeSessionBootstrapCode(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]int{"code": code})
}

func validateSessionKnownFields(raw map[string]json.RawMessage) error {
	allowed := map[string]struct{}{
		"instanceId": {},
		"key":        {},
		"sdkVersion": {},
		"platform":   {},
		"deviceId":   {},
	}
	for k := range raw {
		if _, ok := allowed[k]; !ok {
			return errors.New("unknown field")
		}
	}
	return nil
}

func validateSessionInstanceIDField(instanceRaw json.RawMessage, hasInstance bool) error {
	if !hasInstance {
		return errors.New("missing instanceId")
	}
	var s string
	if err := json.Unmarshal(instanceRaw, &s); err != nil {
		return err
	}
	if strings.TrimSpace(s) == "" {
		return errors.New("empty instanceId")
	}
	if _, err := uuid.Parse(strings.TrimSpace(s)); err != nil {
		return err
	}
	return nil
}

func validateSessionShapeBeforeKeyLookup(instanceRaw json.RawMessage, hasInstance bool, raw map[string]json.RawMessage) error {
	if err := validateSessionInstanceIDField(instanceRaw, hasInstance); err != nil {
		return err
	}
	platformRaw, hasPlatform := raw["platform"]
	if !hasPlatform {
		return errors.New("missing platform")
	}
	var platform string
	if err := json.Unmarshal(platformRaw, &platform); err != nil {
		return err
	}
	if _, ok := allowedSessionPlatforms[platform]; !ok {
		return errors.New("bad platform")
	}
	sdkRaw, hasSDK := raw["sdkVersion"]
	if !hasSDK {
		return errors.New("missing sdkVersion")
	}
	var sdkVersion string
	if err := json.Unmarshal(sdkRaw, &sdkVersion); err != nil {
		return err
	}
	n := utf8.RuneCountInString(sdkVersion)
	if n < 1 || n > 32 {
		return errors.New("bad sdkVersion")
	}
	return nil
}

func parseSessionDeviceFields(raw map[string]json.RawMessage) (platform, deviceID string, err error) {
	platformRaw, hasPlatform := raw["platform"]
	if !hasPlatform {
		return "", "", errors.New("missing platform")
	}
	if err := json.Unmarshal(platformRaw, &platform); err != nil {
		return "", "", err
	}
	if _, ok := allowedSessionPlatforms[platform]; !ok {
		return "", "", errors.New("bad platform")
	}
	if devRaw, ok := raw["deviceId"]; ok {
		if err := json.Unmarshal(devRaw, &deviceID); err != nil {
			return "", "", err
		}
		deviceID = strings.TrimSpace(deviceID)
		if deviceID == "" {
			return "", "", nil
		}
		if utf8.RuneCountInString(deviceID) > 64 {
			return "", "", errors.New("deviceId too long")
		}
		for _, r := range deviceID {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
				continue
			}
			return "", "", errors.New("deviceId charset")
		}
	}
	return platform, deviceID, nil
}

func parseSessionInstanceID(instanceRaw json.RawMessage) (uuid.UUID, error) {
	var s string
	if err := json.Unmarshal(instanceRaw, &s); err != nil {
		return uuid.UUID{}, err
	}
	return uuid.Parse(strings.TrimSpace(s))
}

func sessionInstanceKeyMatches(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, keyPlain string) (bool, error) {
	hash := instancekey.HashPlaintext(keyPlain)
	rows, err := pool.Query(ctx, `
		SELECT key_hash FROM instance_keys
		WHERE instance_id = $1 AND revoked_at IS NULL
	`, instanceID)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	match := 0
	foundRow := false
	for rows.Next() {
		foundRow = true
		var stored string
		if err := rows.Scan(&stored); err != nil {
			return false, err
		}
		if subtle.ConstantTimeCompare([]byte(stored), []byte(hash)) == 1 {
			match = 1
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	if !foundRow {
		return false, nil
	}
	return match == 1, nil
}
