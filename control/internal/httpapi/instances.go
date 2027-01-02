package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type instanceJSON struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Status            string `json:"status"`
	DisplayStatus     string `json:"displayStatus"`
	ExpireAt          string `json:"expireAt"`
	DeviceLimit       int    `json:"deviceLimit"`
	ConcurrencyLimit  int    `json:"concurrencyLimit"`
	BandwidthMbps     int    `json:"bandwidthMbps"`
	CreatedAt         string `json:"createdAt"`
}

var beforeInstanceInsert func(instanceID uuid.UUID, caBase string)

// SetBeforeInstanceInsert is only for tests; it runs after CA files are written and before the DB insert.
func SetBeforeInstanceInsert(fn func(instanceID uuid.UUID, caBase string)) {
	beforeInstanceInsert = fn
}

func handlePostInstances(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}

		var body struct {
			Name string `json:"name"`
		}
		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		name, valid := normalizeInstanceName(body.Name)
		if !valid {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		customerID, err := uuid.Parse(sess.UserID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		out, err := insertInstanceForCustomer(r.Context(), pool, customerID, name)
		if err != nil {
			if errors.Is(err, errInstanceCapReached) {
				writeJSONError(w, http.StatusForbidden, "instance_cap_reached", "instance cap reached")
				return
			}
			if errors.Is(err, errInstanceNameTaken) {
				writeJSONError(w, http.StatusConflict, "name_taken", "name taken")
				return
			}
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(out)
	}
}

func effectiveDisplayStatus(status string, expireAt time.Time) string {
	if status == "active" && !expireAt.After(time.Now().UTC()) {
		return "expired"
	}
	return status
}

func instanceFromRow(id uuid.UUID, name, status string, deviceLimit, concurrencyLimit, bandwidthMbps int, createdAt, expireAt time.Time) instanceJSON {
	return instanceJSON{
		ID:               strings.ToLower(id.String()),
		Name:             name,
		Status:           status,
		DisplayStatus:    effectiveDisplayStatus(status, expireAt),
		ExpireAt:         expireAt.UTC().Format(time.RFC3339Nano),
		DeviceLimit:      deviceLimit,
		ConcurrencyLimit: concurrencyLimit,
		BandwidthMbps:    bandwidthMbps,
		CreatedAt:        createdAt.UTC().Format(time.RFC3339Nano),
	}
}

func handleGetInstances(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}

		q := r.URL.Query()
		paginate := true
		var limit int
		if q.Has("limit") {
			parsedLimit, parseErr := parseInstanceListLimit(q.Get("limit"))
			if parseErr != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
				return
			}
			limit = parsedLimit
		} else {
			if err := pool.QueryRow(r.Context(), "SELECT page_size FROM system_settings WHERE id = 1").Scan(&limit); err != nil {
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
			SELECT id, name, status, device_limit, concurrency_limit, bandwidth_mbps, created_at, expire_at
			FROM instances
			WHERE customer_id = $1`
		args := []interface{}{sess.UserID}
		argN := 2
		if hasCursor {
			query += fmt.Sprintf(" AND (created_at, id) > ($%d, $%d)", argN, argN+1)
			args = append(args, cursorTime, cursorID)
			argN += 2
		}
		query += " ORDER BY created_at ASC, id ASC"
		fetchLimit := 0
		if paginate {
			fetchLimit = limit + 1
			query += fmt.Sprintf(" LIMIT $%d", argN)
			args = append(args, fetchLimit)
		}

		rows, err := pool.Query(r.Context(), query, args...)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()

		items := make([]instanceJSON, 0)
		rowCreated := make([]time.Time, 0)
		rowIDs := make([]uuid.UUID, 0)
		for rows.Next() {
			var (
				id               uuid.UUID
				name             string
				status           string
				deviceLimit      int
				concurrencyLimit int
				bandwidthMbps    int
				createdAt        time.Time
				expireAt         time.Time
			)
			if err := rows.Scan(&id, &name, &status, &deviceLimit, &concurrencyLimit, &bandwidthMbps, &createdAt, &expireAt); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			items = append(items, instanceFromRow(id, name, status, deviceLimit, concurrencyLimit, bandwidthMbps, createdAt, expireAt))
			rowCreated = append(rowCreated, createdAt)
			rowIDs = append(rowIDs, id)
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if paginate && len(items) > limit {
			items = items[:limit]
		}
		nextCursor := ""
		if paginate && len(items) == limit {
			last := len(items) - 1
			nextCursor = encodeInstanceCursor(rowCreated[last], rowIDs[last])
		}

		payload := map[string]interface{}{
			"items":      items,
			"nextCursor": nextCursor,
		}
		if !hasCursor {
			customerID, parseErr := uuid.Parse(sess.UserID)
			if parseErr == nil {
				if count, capLimit, qErr := customerInstanceQuota(r.Context(), pool, customerID); qErr == nil {
					payload["instanceQuota"] = map[string]int{
						"count": count,
						"limit": capLimit,
					}
				}
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func handleGetInstance(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}
		rawID := strings.TrimSpace(r.PathValue("id"))
		instanceID, err := uuid.Parse(rawID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		var (
			name             string
			status           string
			deviceLimit      int
			concurrencyLimit int
			bandwidthMbps    int
			createdAt        time.Time
			expireAt         time.Time
		)
		err = pool.QueryRow(r.Context(), `
			SELECT name, status, device_limit, concurrency_limit, bandwidth_mbps, created_at, expire_at
			FROM instances
			WHERE id = $1 AND customer_id = $2
		`, instanceID, sess.UserID).Scan(&name, &status, &deviceLimit, &concurrencyLimit, &bandwidthMbps, &createdAt, &expireAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(instanceFromRow(instanceID, name, status, deviceLimit, concurrencyLimit, bandwidthMbps, createdAt, expireAt))
	}
}

func handleDisableInstance(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}
		rawID := strings.TrimSpace(r.PathValue("id"))
		instanceID, err := uuid.Parse(rawID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		var status string
		err = pool.QueryRow(r.Context(), `
			SELECT status FROM instances WHERE id = $1 AND customer_id = $2
		`, instanceID, sess.UserID).Scan(&status)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if status == "expired" {
			writeJSONError(w, http.StatusConflict, "instance_inactive", "instance inactive")
			return
		}

		_, err = pool.Exec(r.Context(), `
			UPDATE instances SET status = 'disabled'
			WHERE id = $1 AND customer_id = $2
		`, instanceID, sess.UserID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleEnableInstance(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}
		rawID := strings.TrimSpace(r.PathValue("id"))
		instanceID, err := uuid.Parse(rawID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		var status string
		var expireOK bool
		err = pool.QueryRow(r.Context(), `
			SELECT status, expire_at > now() FROM instances WHERE id = $1 AND customer_id = $2
		`, instanceID, sess.UserID).Scan(&status, &expireOK)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if status == "active" {
			if !expireOK {
				writeJSONError(w, http.StatusConflict, "instance_expired", "instance expired")
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if !expireOK {
			writeJSONError(w, http.StatusConflict, "instance_expired", "instance expired")
			return
		}
		customerID, parseErr := uuid.Parse(sess.UserID)
		if parseErr != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		err = activateInactiveInstance(r.Context(), pool, customerID, instanceID)
		if err != nil {
			if errors.Is(err, errInstanceCapReached) {
				writeJSONError(w, http.StatusForbidden, "instance_cap_reached", "instance cap reached")
				return
			}
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusConflict, "instance_inactive", "instance inactive")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleDeleteInstance(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}
		rawID := strings.TrimSpace(r.PathValue("id"))
		instanceID, err := uuid.Parse(rawID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		custID, err := uuid.Parse(sess.UserID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		deleted, err := deleteInstanceRecord(r.Context(), pool, instanceID, custID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !deleted {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func normalizeInstanceName(name string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", false
	}
	if utf8.RuneCountInString(trimmed) > 64 {
		return "", false
	}
	return trimmed, true
}
