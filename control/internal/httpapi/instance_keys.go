package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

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

func handlePostInstanceKeys(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireCustomer(w, r, rdb)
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
		if status != "active" {
			writeJSONError(w, http.StatusConflict, "instance_inactive", "instance inactive")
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
