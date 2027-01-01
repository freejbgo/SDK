package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/auth"
	"shield/control/internal/mail"
	"shield/control/internal/passwordreset"
	"shield/control/internal/session"
)

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type resetPasswordWithTokenRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"newPassword"`
}

func handlePostForgotPassword(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !enforceIPRateLimit(w, r, rdb, "forgot_password", rateLimitMaxForgotPasswordPOST) {
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		var body forgotPasswordRequest
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		ctx := r.Context()
		email, err := auth.NormalizeEmail(body.Email)
		if err != nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if !enforceRedisRateLimit(ctx, w, rdb, forgotPasswordEmailRateKey(email), rateLimitMaxForgotPasswordPerEmail, forgotPasswordEmailWindowSec) {
			return
		}

		smtpFrom, consoleURL, smtpTr, mailOK := mailOutboundReady(ctx, pool)
		if !mailOK {
			writeJSONError(w, http.StatusServiceUnavailable, "mail_unavailable", "mail unavailable")
			return
		}

		var userID string
		var role string
		err = pool.QueryRow(ctx, `SELECT id::text, role FROM users WHERE email = $1`, email).Scan(&userID, &role)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if role != "customer" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		token, err := passwordreset.Create(ctx, rdb, userID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		link := passwordreset.ResetLink(consoleURL, token)
		subject := "Password reset"
		bodyText := "Use this link within 1 hour to set a new password:\n\n" + link + "\n"
		if err := mail.SendWithTransport(smtpTr, smtpFrom, email, subject, bodyText); err != nil {
			_ = rdb.Del(ctx, "pwdreset:"+token).Err()
			writeJSONError(w, http.StatusServiceUnavailable, "mail_send_failed", "mail send failed")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func handlePostResetPasswordToken(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		dec := json.NewDecoder(limitRequestBody(w, r.Body))
		dec.DisallowUnknownFields()
		var body resetPasswordWithTokenRequest
		if err := dec.Decode(&body); err != nil {
			if writeBodyTooLargeIfNeeded(w, err) {
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		pwLen := len(body.NewPassword)
		if pwLen < 8 || pwLen > 72 || strings.TrimSpace(body.Token) == "" {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		ctx := r.Context()
		userID, err := passwordreset.Consume(ctx, rdb, body.Token)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_token", "invalid token")
			return
		}

		hash, err := argon2id.CreateHash(body.NewPassword, &registerHashParams)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		tag, err := pool.Exec(ctx, `UPDATE users SET password_hash = $2 WHERE id = $1::uuid AND role = 'customer'`, userID, hash)
		if err != nil || tag.RowsAffected() == 0 {
			writeJSONError(w, http.StatusBadRequest, "invalid_token", "invalid token")
			return
		}
		_ = session.RevokeAll(ctx, rdb, userID)
		w.WriteHeader(http.StatusNoContent)
	}
}