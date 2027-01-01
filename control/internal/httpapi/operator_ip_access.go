package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/ipaccess"
)

type ipAccessScopePayload struct {
	Mode       string   `json:"mode"`
	Entries    []string `json:"entries"`
	GeoRegions []string `json:"geoRegions"`
}

type ipAccessPutBody struct {
	Control     ipAccessScopePayload `json:"control"`
	Session     ipAccessScopePayload `json:"session"`
	NodeIngress ipAccessScopePayload `json:"nodeIngress"`
}

func handleGetOperatorIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}
		if err := refreshIPAccessCache(r.Context(), pool); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"control":     ipAccessPolicyJSON(ipaccess.ScopeControl),
			"session":     ipAccessPolicyJSON(ipaccess.ScopeSession),
			"nodeIngress": ipAccessPolicyJSON(ipaccess.ScopeNodeIngress),
		})
	}
}

func handlePutOperatorIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		dec := json.NewDecoder(limitIPAccessRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		var body ipAccessPutBody
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		updates := []struct {
			scope string
			mode  string
			list  []string
			geo   []string
			col   string
		}{
			{ipaccess.ScopeControl, body.Control.Mode, body.Control.Entries, body.Control.GeoRegions, "ip_access_control_mode"},
			{ipaccess.ScopeSession, body.Session.Mode, body.Session.Entries, body.Session.GeoRegions, "ip_access_session_mode"},
			{ipaccess.ScopeNodeIngress, body.NodeIngress.Mode, body.NodeIngress.Entries, body.NodeIngress.GeoRegions, "ip_access_node_ingress_mode"},
		}
		normalized := make(map[string][]string, 3)
		normalizedGeo := make(map[string][]string, 3)
		for _, u := range updates {
			if !validIPAccessMode(u.mode) {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			seen := map[string]struct{}{}
			out := make([]string, 0, len(u.list))
			for _, raw := range u.list {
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
			normalized[u.scope] = out
			seenGeo := map[string]struct{}{}
			geoOut := make([]string, 0, len(u.geo))
			for _, raw := range u.geo {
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
			normalizedGeo[u.scope] = geoOut
		}
		ctx := r.Context()
		tx, err := pool.Begin(ctx)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()
		for _, u := range updates {
			if _, err := tx.Exec(ctx, `UPDATE system_settings SET `+u.col+` = $1 WHERE id = 1`, u.mode); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM ip_access_entries`); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if _, err := tx.Exec(ctx, `DELETE FROM ip_access_geo_entries`); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		modeByScope := map[string]string{
			ipaccess.ScopeControl:     body.Control.Mode,
			ipaccess.ScopeSession:     body.Session.Mode,
			ipaccess.ScopeNodeIngress: body.NodeIngress.Mode,
		}
		for scope, cidrs := range normalized {
			if modeByScope[scope] == ipaccess.ModeOpen {
				continue
			}
			for _, cidr := range cidrs {
				if _, err := tx.Exec(ctx, `
					INSERT INTO ip_access_entries (scope, cidr) VALUES ($1, $2)
				`, scope, cidr); err != nil {
					writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
					return
				}
			}
		}
		for scope, codes := range normalizedGeo {
			if modeByScope[scope] == ipaccess.ModeOpen {
				continue
			}
			for _, code := range codes {
				if _, err := tx.Exec(ctx, `
					INSERT INTO ip_access_geo_entries (scope, region_code) VALUES ($1, $2)
				`, scope, code); err != nil {
					writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
					return
				}
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE system_settings SET config_epoch = config_epoch + 1 WHERE id = 1`); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		_ = refreshIPAccessCache(ctx, pool)
		writeOperatorAudit(ctx, pool, sess.UserID, "security.ip_access", "system", "1", map[string]any{
			"controlMode":     body.Control.Mode,
			"sessionMode":     body.Session.Mode,
			"nodeIngressMode": body.NodeIngress.Mode,
		})
		w.WriteHeader(http.StatusNoContent)
	}
}

func validIPAccessMode(m string) bool {
	switch m {
	case ipaccess.ModeOpen, ipaccess.ModeBlacklist, ipaccess.ModeWhitelist:
		return true
	default:
		return false
	}
}