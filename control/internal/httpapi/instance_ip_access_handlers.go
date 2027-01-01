package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/ipaccess"
)

func handleGetInstanceScopedIPAccess(pool *pgxpool.Pool, rdb *redis.Client, scope string, operator bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		var customerID uuid.UUID
		if operator {
			if _, ok := requireOperator(w, r, rdb); !ok {
				return
			}
		} else {
			sess, ok := requireCustomer(w, r, pool, rdb)
			if !ok {
				return
			}
			var err error
			customerID, err = uuid.Parse(sess.UserID)
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
				return
			}
		}
		instanceID, ok := parsePathUUID(w, r, "id")
		if !ok {
			return
		}
		ctx := r.Context()
		if !operator {
			owns, err := customerOwnsInstance(ctx, pool, instanceID, customerID)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			if !owns {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
		} else {
			exists, err := instanceExists(ctx, pool, instanceID)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			if !exists {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
		}
		if err := refreshIPAccessCache(ctx, pool); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		body, err := instanceScopedPolicyJSON(ctx, pool, instanceID, scope)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(body)
	}
}

func handlePutInstanceScopedIPAccess(pool *pgxpool.Pool, rdb *redis.Client, scope string, operator bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.NotFound(w, r)
			return
		}
		var auditUserID string
		var customerID uuid.UUID
		if operator {
			sess, ok := requireOperator(w, r, rdb)
			if !ok {
				return
			}
			auditUserID = sess.UserID
		} else {
			sess, ok := requireCustomer(w, r, pool, rdb)
			if !ok {
				return
			}
			var err error
			customerID, err = uuid.Parse(sess.UserID)
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
				return
			}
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
		if !validInstanceScopedIPMode(body.Mode) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		cidrs, geoOut, ok := normalizeIPAccessScopePayload(w, body)
		if !ok {
			return
		}
		ctx := r.Context()
		if operator {
			exists, err := instanceExists(ctx, pool, instanceID)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			if !exists {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
		} else {
			owns, err := customerOwnsInstance(ctx, pool, instanceID, customerID)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			if !owns {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
		}
		cfg, okScope := instanceIPScopeConfigFor(scope)
		if !okScope {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := saveInstanceScopedIPAccess(ctx, tx, instanceID, scope, body.Mode, cidrs, geoOut); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if operator {
			writeOperatorAudit(ctx, pool, auditUserID, cfg.auditAction, "instance", instanceID.String(), map[string]any{
				"mode": body.Mode,
			})
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func normalizeIPAccessScopePayload(w http.ResponseWriter, body ipAccessScopePayload) (cidrs, geo []string, ok bool) {
	seen := map[string]struct{}{}
	for _, raw := range body.Entries {
		cidr, err := ipaccess.NormalizeEntry(raw)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return nil, nil, false
		}
		if _, dup := seen[cidr]; dup {
			continue
		}
		seen[cidr] = struct{}{}
		cidrs = append(cidrs, cidr)
	}
	seenGeo := map[string]struct{}{}
	for _, raw := range body.GeoRegions {
		code, err := ipaccess.NormalizeGeoRegion(raw)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return nil, nil, false
		}
		if _, dup := seenGeo[code]; dup {
			continue
		}
		seenGeo[code] = struct{}{}
		geo = append(geo, code)
	}
	return cidrs, geo, true
}