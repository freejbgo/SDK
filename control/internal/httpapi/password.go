package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/session"
)

type changePasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

func handleChangePassword(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}

		token, ok := session.BearerToken(r.Header.Get("Authorization"))
		if !ok || token == "" {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		sess, err := session.Get(r.Context(), rdb, token)
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}

		req, ok := decodeChangePasswordRequest(w, r)
		if !ok {
			return
		}

		var passwordHash string
		err = pool.QueryRow(r.Context(),
			"SELECT password_hash FROM users WHERE id = $1::uuid",
			sess.UserID,
		).Scan(&passwordHash)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		match, err := comparePasswordAndHash(req.OldPassword, passwordHash)
		if err != nil || !match {
			writeJSONError(w, http.StatusUnauthorized, "wrong_password", "wrong password")
			return
		}

		newLen := len(req.NewPassword)
		if newLen < 8 || newLen > 72 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		hash, err := argon2id.CreateHash(req.NewPassword, &registerHashParams)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if _, err := pool.Exec(r.Context(),
			"UPDATE users SET password_hash = $1 WHERE id = $2::uuid",
			hash, sess.UserID,
		); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if err := session.RevokeAll(r.Context(), rdb, sess.UserID); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func decodeChangePasswordRequest(w http.ResponseWriter, r *http.Request) (changePasswordRequest, bool) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxLoginBodyBytes))
	dec.DisallowUnknownFields()
	var req changePasswordRequest
	if err := dec.Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "body_too_large", "body too large")
			return changePasswordRequest{}, false
		}
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
		return changePasswordRequest{}, false
	}
	return req, true
}
