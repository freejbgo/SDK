package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/ipaccess"
)

func handleGetOperatorInstanceSessionIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}
		instanceID, ok := parsePathUUID(w, r, "id")
		if !ok {
			return
		}
		ctx := r.Context()
		exists, err := instanceExists(ctx, pool, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !exists {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		if err := refreshIPAccessCache(ctx, pool); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		body, err := instanceSessionPolicyJSON(ctx, pool, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(body)
	}
}

func handlePutOperatorInstanceSessionIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}
		instanceID, ok := parsePathUUID(w, r, "id")
		if !ok {
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		dec := json.NewDecoder(limitIPAccessRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		var body ipAccessScopePayload
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if !validInstanceSessionIPMode(body.Mode) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		seen := map[string]struct{}{}
		out := make([]string, 0, len(body.Entries))
		for _, raw := range body.Entries {
			cidr, err := ipaccess.NormalizeEntry(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			if _, dup := seen[cidr]; dup {
				continue
			}
			seen[cidr] = struct{}{}
			out = append(out, cidr)
		}
		seenGeo := map[string]struct{}{}
		geoOut := make([]string, 0, len(body.GeoRegions))
		for _, raw := range body.GeoRegions {
			code, err := ipaccess.NormalizeGeoRegion(raw)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			if _, dup := seenGeo[code]; dup {
				continue
			}
			seenGeo[code] = struct{}{}
			geoOut = append(geoOut, code)
		}
		ctx := r.Context()
		exists, err := instanceExists(ctx, pool, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !exists {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `
			UPDATE instances SET ip_access_session_mode = $2 WHERE id = $1
		`, instanceID, body.Mode); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if _, err := tx.Exec(ctx, `DELETE FROM instance_ip_access_entries WHERE instance_id = $1`, instanceID); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if _, err := tx.Exec(ctx, `DELETE FROM instance_ip_access_geo_entries WHERE instance_id = $1`, instanceID); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if body.Mode != ipaccess.ModeInherit {
			for _, cidr := range out {
				if _, err := tx.Exec(ctx, `
					INSERT INTO instance_ip_access_entries (instance_id, cidr) VALUES ($1, $2)
				`, instanceID, cidr); err != nil {
					writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
					return
				}
			}
			for _, code := range geoOut {
				if _, err := tx.Exec(ctx, `
					INSERT INTO instance_ip_access_geo_entries (instance_id, region_code) VALUES ($1, $2)
				`, instanceID, code); err != nil {
					writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
					return
				}
			}
		}
		if err := tx.Commit(ctx); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		writeOperatorAudit(ctx, pool, sess.UserID, "instance.ip_access.session", "instance", instanceID.String(), map[string]any{
			"mode": body.Mode,
		})
		w.WriteHeader(http.StatusNoContent)
	}
}