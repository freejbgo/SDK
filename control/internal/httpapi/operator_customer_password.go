package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/session"
)

type operatorResetCustomerPasswordBody struct {
	NewPassword string `json:"newPassword"`
}

func handlePostOperatorCustomerPassword(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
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

		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		var body operatorResetCustomerPasswordBody
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		pwLen := len(body.NewPassword)
		if pwLen < 8 || pwLen > 72 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		ctx := r.Context()
		var updated uuid.UUID
		err = pool.QueryRow(ctx, `
			SELECT id FROM users WHERE id = $1 AND role = 'customer'
		`, customerID).Scan(&updated)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		hash, err := argon2id.CreateHash(body.NewPassword, &registerHashParams)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		tag, err := pool.Exec(ctx, `
			UPDATE users SET password_hash = $2 WHERE id = $1 AND role = 'customer'
		`, customerID, hash)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if tag.RowsAffected() == 0 {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		_ = session.RevokeAll(ctx, rdb, customerID.String())
		writeOperatorAudit(ctx, pool, sess.UserID, "customer.reset_password", "customer", customerID.String(), nil)

		w.WriteHeader(http.StatusNoContent)
	}
}