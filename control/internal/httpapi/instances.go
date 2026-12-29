package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/ca"
)

type instanceJSON struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Status            string `json:"status"`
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

		caBase, err := ca.Dir()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		instanceID := uuid.New()
		if err := ca.WriteInstanceClientCA(caBase, instanceID); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if beforeInstanceInsert != nil {
			beforeInstanceInsert(instanceID, caBase)
		}

		var (
			deviceLimit      int
			concurrencyLimit int
			bandwidthMbps    int
			createdAt        time.Time
			expireAt         time.Time
		)
		err = pool.QueryRow(r.Context(), `
			INSERT INTO instances (
				id, customer_id, name, status, expire_at,
				device_limit, concurrency_limit, bandwidth_mbps
			)
			SELECT
				$1, $2, $3, 'active',
				now() + (COALESCE(u.default_trial_days, s.trial_days) || ' days')::interval,
				COALESCE(u.default_device_limit, s.trial_device_limit),
				COALESCE(u.default_concurrency_limit, s.trial_concurrency),
				COALESCE(u.default_bandwidth_mbps, s.trial_bandwidth_mbps)
			FROM system_settings s
			CROSS JOIN users u
			WHERE s.id = 1 AND u.id = $2
			RETURNING device_limit, concurrency_limit, bandwidth_mbps, created_at, expire_at
		`, instanceID, sess.UserID, name).Scan(
			&deviceLimit, &concurrencyLimit, &bandwidthMbps, &createdAt, &expireAt,
		)
		if err != nil {
			_ = ca.RemoveInstanceClientCA(caBase, instanceID)
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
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
		_ = json.NewEncoder(w).Encode(instanceFromRow(instanceID, name, "active", deviceLimit, concurrencyLimit, bandwidthMbps, createdAt, expireAt))
	}
}

func instanceFromRow(id uuid.UUID, name, status string, deviceLimit, concurrencyLimit, bandwidthMbps int, createdAt, expireAt time.Time) instanceJSON {
	return instanceJSON{
		ID:               strings.ToLower(id.String()),
		Name:             name,
		Status:           status,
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

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"items":      items,
			"nextCursor": nextCursor,
		})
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
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if !expireOK {
			writeJSONError(w, http.StatusConflict, "instance_expired", "instance expired")
			return
		}

		_, err = pool.Exec(r.Context(), `
			UPDATE instances SET status = 'active'
			WHERE id = $1 AND customer_id = $2
		`, instanceID, sess.UserID)
		if err != nil {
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

		var deletedID uuid.UUID
		err = pool.QueryRow(r.Context(),
			`DELETE FROM instances WHERE id = $1 AND customer_id = $2 RETURNING id`,
			instanceID, sess.UserID,
		).Scan(&deletedID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if caBase, err := ca.Dir(); err == nil {
			if err := ca.RemoveInstanceClientCA(caBase, deletedID); err != nil {
				log.Printf("instance %s: client CA file removal failed: %v", deletedID, err)
			}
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
