package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/instancekey"
)

type instanceKeyCreateJSON struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Prefix string `json:"prefix"`
}

type instanceKeyListJSON struct {
	ID        string  `json:"id"`
	Prefix    string  `json:"prefix"`
	CreatedAt string  `json:"createdAt"`
	RevokedAt *string `json:"revokedAt"`
}

func handleGetInstanceKeys(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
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

		var found int
		err = pool.QueryRow(r.Context(), `
			SELECT 1 FROM instances WHERE id = $1 AND customer_id = $2
		`, instanceID, sess.UserID).Scan(&found)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		rows, err := pool.Query(r.Context(), `
			SELECT id, prefix, created_at, revoked_at
			FROM instance_keys
			WHERE instance_id = $1
			ORDER BY created_at ASC, id ASC
		`, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer rows.Close()

		items := make([]instanceKeyListJSON, 0)
		for rows.Next() {
			var (
				id        uuid.UUID
				prefix    string
				createdAt time.Time
				revokedAt *time.Time
			)
			if err := rows.Scan(&id, &prefix, &createdAt, &revokedAt); err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			var revokedJSON *string
			if revokedAt != nil {
				formatted := revokedAt.UTC().Format(time.RFC3339Nano)
				revokedJSON = &formatted
			}
			items = append(items, instanceKeyListJSON{
				ID:        id.String(),
				Prefix:    prefix,
				CreatedAt: createdAt.UTC().Format(time.RFC3339Nano),
				RevokedAt: revokedJSON,
			})
		}
		if err := rows.Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"items": items,
		})
	}
}

func handlePostInstanceKeys(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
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
		if !instanceAllowsForwardRuleMutations(status, expireOK) {
			writeForwardRuleMutationDenied(w, status, expireOK)
			return
		}

		var (
			keyID    uuid.UUID
			plain    string
			keyHash  string
			prefix   string
			inserted bool
		)
		for attempt := 0; attempt < 5; attempt++ {
			plain, keyHash, prefix, err = instancekey.Generate()
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			err = pool.QueryRow(r.Context(), `
				INSERT INTO instance_keys (instance_id, key_hash, prefix)
				VALUES ($1, $2, $3)
				RETURNING id
			`, instanceID, keyHash, prefix).Scan(&keyID)
			if err == nil {
				inserted = true
				break
			}
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				continue
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !inserted {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(instanceKeyCreateJSON{
			ID:     keyID.String(),
			Key:    plain,
			Prefix: prefix,
		})
	}
}

func handleRevokeInstanceKey(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireCustomer(w, r, pool, rdb)
		if !ok {
			return
		}
		rawInstanceID := strings.TrimSpace(r.PathValue("id"))
		instanceID, err := uuid.Parse(rawInstanceID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		rawKeyID := strings.TrimSpace(r.PathValue("keyId"))
		keyID, err := uuid.Parse(rawKeyID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		var revokedAt *time.Time
		err = pool.QueryRow(r.Context(), `
			SELECT k.revoked_at
			FROM instance_keys k
			INNER JOIN instances i ON i.id = k.instance_id
			WHERE k.id = $1 AND k.instance_id = $2 AND i.customer_id = $3
		`, keyID, instanceID, sess.UserID).Scan(&revokedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if revokedAt != nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		_, err = pool.Exec(r.Context(), `
			UPDATE instance_keys SET revoked_at = now()
			WHERE id = $1 AND instance_id = $2 AND revoked_at IS NULL
		`, keyID, instanceID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
