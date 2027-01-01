package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type sessionReleaseRequest struct {
	InstanceID string `json:"instanceId"`
	Key        string `json:"key"`
	CertSerial string `json:"certSerial"`
}

func handlePostSessionRelease(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !enforceIPRateLimit(w, r, rdb, "session_release", rateLimitMaxSessionPOST) {
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		var body sessionReleaseRequest
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		instanceID, err := uuid.Parse(strings.TrimSpace(body.InstanceID))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		key := strings.TrimSpace(body.Key)
		serial := strings.TrimSpace(strings.ToLower(body.CertSerial))
		if key == "" || serial == "" || len(serial) > 64 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		ctx := r.Context()
		keyOK, err := sessionInstanceKeyMatches(ctx, pool, instanceID, key)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !keyOK {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}

		if ok, err := sessionIPAccessAllowedForInstance(ctx, pool, instanceID, sessionClientIP(r)); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		} else if !ok {
			writeJSONError(w, http.StatusForbidden, "ip_not_allowed", "ip not allowed")
			return
		}

		tag, err := pool.Exec(ctx, `
			DELETE FROM sessions
			WHERE instance_id = $1 AND cert_serial = $2
		`, instanceID, serial)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"released": tag.RowsAffected() > 0,
		})
	}
}