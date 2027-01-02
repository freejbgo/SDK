package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/ca"
	"shield/control/internal/session"
)

type operatorCustomerJSON struct {
	ID                   string                  `json:"id"`
	LoginName            string                  `json:"loginName"`
	Email                string                  `json:"email"`
	Status               string                  `json:"status"`
	CreatedAt            string                  `json:"createdAt"`
	InstanceCount        int                     `json:"instanceCount"`
	InstanceLimit        int                     `json:"instanceLimit"`
	MaxInstances         *int                    `json:"maxInstances,omitempty"`
	NewInstanceDefaults  newInstanceDefaultsJSON `json:"newInstanceDefaults"`
}

func handleGetOperatorCustomers(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		ctx := r.Context()
		q := r.URL.Query()
		var limit int
		if q.Has("limit") {
			parsedLimit, parseErr := parseInstanceListLimit(q.Get("limit"))
			if parseErr != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			limit = parsedLimit
		} else {
			if err := pool.QueryRow(ctx, "SELECT page_size FROM system_settings WHERE id = 1").Scan(&limit); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
		}

		cursorParam := strings.TrimSpace(q.Get("cursor"))
		var (
			cursorTime time.Time
			cursorID   uuid.UUID
			hasCursor  bool
		)
		if cursorParam != "" {
			if err := validateInstanceListCursorParam(cursorParam); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			var decodeErr error
			cursorTime, cursorID, decodeErr = decodeInstanceCursor(cursorParam)
			if decodeErr != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			hasCursor = true
		}

		query := `
			SELECT u.id, u.login_name, u.email, u.status, u.created_at,
				(SELECT COUNT(*)::int FROM instances i WHERE i.customer_id = u.id
					AND (i.status = 'disabled' OR (i.status = 'active' AND i.expire_at > now()))),
				u.default_trial_days, u.default_device_limit,
				u.default_concurrency_limit, u.default_bandwidth_mbps,
				u.max_instances,
				COALESCE(u.max_instances, (SELECT trial_max_instances FROM system_settings WHERE id = 1)) AS instance_limit
			FROM users u
			WHERE u.role = 'customer'`
		args := []interface{}{}
		argN := 1
		if hasCursor {
			query += fmt.Sprintf(" AND (u.created_at, u.id) > ($%d, $%d)", argN, argN+1)
			args = append(args, cursorTime, cursorID)
			argN += 2
		}
		query += " ORDER BY u.created_at ASC, u.id ASC"
		fetchLimit := limit + 1
		query += fmt.Sprintf(" LIMIT $%d", argN)
		args = append(args, fetchLimit)

		rows, err := pool.Query(ctx, query, args...)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()

		items := make([]operatorCustomerJSON, 0)
		rowCreated := make([]time.Time, 0)
		rowIDs := make([]uuid.UUID, 0)
		for rows.Next() {
			var (
				id        uuid.UUID
				loginName string
				email     string
				status    string
				createdAt time.Time
				count     int
				trial     *int
				device    *int
				concur    *int
				bw        *int
				maxInst   *int
				instLimit int
			)
			if err := rows.Scan(&id, &loginName, &email, &status, &createdAt, &count, &trial, &device, &concur, &bw, &maxInst, &instLimit); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			items = append(items, operatorCustomerJSON{
				ID:                  strings.ToLower(id.String()),
				LoginName:           loginName,
				Email:               email,
				Status:              status,
				CreatedAt:           createdAt.UTC().Format(time.RFC3339Nano),
				InstanceCount:       count,
				InstanceLimit:       instLimit,
				MaxInstances:        maxInst,
				NewInstanceDefaults: newInstanceDefaultsFromRow(trial, device, concur, bw),
			})
			rowCreated = append(rowCreated, createdAt)
			rowIDs = append(rowIDs, id)
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if len(items) > limit {
			items = items[:limit]
		}
		nextCursor := ""
		if len(items) == limit {
			last := len(items) - 1
			nextCursor = encodeInstanceCursor(rowCreated[last], rowIDs[last])
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items":      items,
			"nextCursor": nextCursor,
		})
	}
}

func handlePatchOperatorCustomer(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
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

		rawID := strings.TrimSpace(r.PathValue("id"))
		customerID, err := uuid.Parse(rawID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		var raw map[string]json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if len(raw) == 0 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		ctx := r.Context()
		var updated uuid.UUID
		statusMsg, hasStatus := raw["status"]
		defaultsMsg, hasDefaults := raw["newInstanceDefaults"]
		clearMsg, hasClear := raw["clearNewInstanceDefaults"]
		maxInstMsg, hasMaxInst := raw["maxInstances"]
		clearMaxMsg, hasClearMax := raw["clearMaxInstances"]
		if hasClear {
			if hasStatus || hasDefaults || hasMaxInst || hasClearMax {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			var clear bool
			if err := json.Unmarshal(clearMsg, &clear); err != nil || !clear {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			err = pool.QueryRow(ctx, `
				UPDATE users SET
					default_trial_days = NULL,
					default_device_limit = NULL,
					default_concurrency_limit = NULL,
					default_bandwidth_mbps = NULL
				WHERE id = $1 AND role = 'customer'
				RETURNING id
			`, customerID).Scan(&updated)
		} else if hasClearMax {
			if hasStatus || hasDefaults || hasMaxInst {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			var clear bool
			if err := json.Unmarshal(clearMaxMsg, &clear); err != nil || !clear {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			err = pool.QueryRow(ctx, `
				UPDATE users SET max_instances = NULL
				WHERE id = $1 AND role = 'customer'
				RETURNING id
			`, customerID).Scan(&updated)
		} else {
			patchKinds := 0
			if hasStatus {
				patchKinds++
			}
			if hasDefaults {
				patchKinds++
			}
			if hasMaxInst {
				patchKinds++
			}
			if patchKinds != 1 {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			if hasStatus {
				var status string
				if err := json.Unmarshal(statusMsg, &status); err != nil {
					writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
					return
				}
				status = strings.TrimSpace(status)
				if status != "active" && status != "frozen" {
					writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
					return
				}
				err = pool.QueryRow(ctx, `
					UPDATE users SET status = $2
					WHERE id = $1 AND role = 'customer'
					RETURNING id
				`, customerID, status).Scan(&updated)
				if err == nil && status == "frozen" {
					_ = session.RevokeAll(ctx, rdb, updated.String())
				}
			} else if hasDefaults {
				var defs newInstanceDefaultsJSON
				if err := json.Unmarshal(defaultsMsg, &defs); err != nil || !validateNewInstanceDefaults(defs) {
					writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
					return
				}
				err = pool.QueryRow(ctx, `
					UPDATE users SET
						default_trial_days = $2,
						default_device_limit = $3,
						default_concurrency_limit = $4,
						default_bandwidth_mbps = $5
					WHERE id = $1 AND role = 'customer'
					RETURNING id
				`, customerID, *defs.TrialDays, *defs.DeviceLimit, *defs.DeviceLimit, *defs.BandwidthMbps).Scan(&updated)
			} else if hasMaxInst {
				var max int
				if err := json.Unmarshal(maxInstMsg, &max); err != nil || max < 1 {
					writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
					return
				}
				var existing int
				if err := pool.QueryRow(ctx, countInstancesTowardCapSQL, customerID).Scan(&existing); err != nil {
					writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
					return
				}
				if max < existing {
					writeJSONError(w, http.StatusBadRequest, "max_instances_below_usage", "max instances below current application count")
					return
				}
				err = pool.QueryRow(ctx, `
					UPDATE users SET max_instances = $2
					WHERE id = $1 AND role = 'customer'
					RETURNING id
				`, customerID, max).Scan(&updated)
			} else {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
		}
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		switch {
		case hasClear:
			writeOperatorAudit(ctx, pool, sess.UserID, "customer.clear_defaults", "customer", customerID.String(), nil)
		case hasStatus:
			var status string
			_ = json.Unmarshal(statusMsg, &status)
			action := "customer.unfreeze"
			if strings.TrimSpace(status) == "frozen" {
				action = "customer.freeze"
			}
			writeOperatorAudit(ctx, pool, sess.UserID, action, "customer", customerID.String(), map[string]string{"status": strings.TrimSpace(status)})
		case hasClearMax:
			writeOperatorAudit(ctx, pool, sess.UserID, "customer.clear_max_instances", "customer", customerID.String(), nil)
		case hasMaxInst:
			var max int
			_ = json.Unmarshal(maxInstMsg, &max)
			writeOperatorAudit(ctx, pool, sess.UserID, "customer.max_instances", "customer", customerID.String(), map[string]int{"maxInstances": max})
		case hasDefaults:
			writeOperatorAudit(ctx, pool, sess.UserID, "customer.set_defaults", "customer", customerID.String(), raw["newInstanceDefaults"])
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleDeleteOperatorCustomer(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}

		rawID := strings.TrimSpace(r.PathValue("id"))
		customerID, err := uuid.Parse(rawID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		ctx := r.Context()
		instanceRows, err := pool.Query(ctx, `
			SELECT id FROM instances WHERE customer_id = $1
		`, customerID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		var instanceIDs []uuid.UUID
		for instanceRows.Next() {
			var id uuid.UUID
			if err := instanceRows.Scan(&id); err != nil {
				instanceRows.Close()
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			instanceIDs = append(instanceIDs, id)
		}
		instanceRows.Close()
		if err := instanceRows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		var deleted uuid.UUID
		err = pool.QueryRow(ctx, `
			DELETE FROM users WHERE id = $1 AND role = 'customer' RETURNING id
		`, customerID).Scan(&deleted)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		_ = session.RevokeAll(ctx, rdb, deleted.String())

		if caBase, err := ca.Dir(); err == nil {
			for _, instanceID := range instanceIDs {
				if err := ca.RemoveInstanceClientCA(caBase, instanceID); err != nil {
					// best-effort cleanup
					continue
				}
			}
		}

		writeOperatorAudit(ctx, pool, sess.UserID, "customer.delete", "customer", customerID.String(), map[string]int{"instanceCount": len(instanceIDs)})

		w.WriteHeader(http.StatusNoContent)
	}
}