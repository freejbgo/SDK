package httpapi

import (
	"encoding/json"
	"errors"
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
	ID            string `json:"id"`
	Email         string `json:"email"`
	Status        string `json:"status"`
	CreatedAt     string `json:"createdAt"`
	InstanceCount int    `json:"instanceCount"`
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
		rows, err := pool.Query(ctx, `
			SELECT u.id, u.email, u.status, u.created_at,
				(SELECT COUNT(*)::int FROM instances i WHERE i.customer_id = u.id)
			FROM users u
			WHERE u.role = 'customer'
			ORDER BY u.created_at ASC, u.id ASC
		`)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()

		items := make([]operatorCustomerJSON, 0)
		for rows.Next() {
			var (
				id        uuid.UUID
				email     string
				status    string
				createdAt time.Time
				count     int
			)
			if err := rows.Scan(&id, &email, &status, &createdAt, &count); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			items = append(items, operatorCustomerJSON{
				ID:            strings.ToLower(id.String()),
				Email:         email,
				Status:        status,
				CreatedAt:     createdAt.UTC().Format(time.RFC3339Nano),
				InstanceCount: count,
			})
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items})
	}
}

func handlePatchOperatorCustomer(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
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

		var body struct {
			Status string `json:"status"`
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
		status := strings.TrimSpace(body.Status)
		if status != "active" && status != "frozen" {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		ctx := r.Context()
		var updated uuid.UUID
		err = pool.QueryRow(ctx, `
			UPDATE users SET status = $2
			WHERE id = $1 AND role = 'customer'
			RETURNING id
		`, customerID, status).Scan(&updated)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if status == "frozen" {
			_ = session.RevokeAll(ctx, rdb, updated.String())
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
		if _, ok := requireOperator(w, r, rdb); !ok {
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

		w.WriteHeader(http.StatusNoContent)
	}
}