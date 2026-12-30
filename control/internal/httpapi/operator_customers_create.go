package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/auth"
)

func handlePostOperatorCustomers(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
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

		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		var body struct {
			LoginName string `json:"loginName"`
			Email     string `json:"email"`
			Password  string `json:"password"`
		}
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		loginName, err := auth.NormalizeLoginName(body.LoginName)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		email, err := auth.NormalizeEmail(strings.TrimSpace(body.Email))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		pwLen := len(body.Password)
		if pwLen < 8 || pwLen > 72 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		hash, err := argon2id.CreateHash(body.Password, &registerHashParams)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		ctx := r.Context()
		var (
			id        uuid.UUID
			status    string
			createdAt time.Time
		)
		err = pool.QueryRow(ctx, `
			INSERT INTO users (login_name, email, password_hash, role, email_verified, status)
			VALUES ($1, $2, $3, 'customer', true, 'active')
			RETURNING id, status, created_at
		`, loginName, email, hash).Scan(&id, &status, &createdAt)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				if pgErr.ConstraintName == "users_login_name_key" {
					writeJSONError(w, http.StatusConflict, "login_name_taken", "login name taken")
					return
				}
				writeJSONError(w, http.StatusConflict, "email_taken", "email taken")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		writeOperatorAudit(ctx, pool, sess.UserID, "customer.create", "customer", id.String(), map[string]string{
			"email":     email,
			"loginName": loginName,
		})

		out := operatorCustomerJSON{
			ID:                  strings.ToLower(id.String()),
			LoginName:           loginName,
			Email:               email,
			Status:              status,
			CreatedAt:           createdAt.UTC().Format(time.RFC3339Nano),
			InstanceCount:       0,
			NewInstanceDefaults: newInstanceDefaultsJSON{},
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(out)
	}
}