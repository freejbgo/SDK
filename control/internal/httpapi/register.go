package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/auth"
	"shield/control/internal/emailverify"
	"shield/control/internal/mail"
	"shield/control/internal/session"
)

type registerResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}

var registerHashParams = argon2id.Params{
	Memory:      64 * 1024,
	Iterations:  2,
	Parallelism: 2,
	SaltLength:  16,
	KeyLength:   32,
}

func handleRegister(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}

		req, ok := decodeRegisterRequest(w, r)
		if !ok {
			return
		}

		var registrationEnabled bool
		var emailVerificationRequired bool
		err := pool.QueryRow(r.Context(),
			"SELECT registration_enabled, email_verification_required FROM system_settings WHERE id = 1",
		).Scan(&registrationEnabled, &emailVerificationRequired)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !registrationEnabled {
			writeJSONError(w, http.StatusForbidden, "registration_closed", "registration closed")
			return
		}
		email, err := auth.NormalizeEmail(req.Email)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		pwLen := len(req.Password)
		if pwLen < 8 || pwLen > 72 {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		hash, err := argon2id.CreateHash(req.Password, &registerHashParams)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		emailVerified := true
		if emailVerificationRequired {
			smtpFrom, consoleURL, mailOK := mailOutboundReady(r.Context(), pool)
			if !mailOK {
				writeJSONError(w, http.StatusServiceUnavailable, "mail_unavailable", "mail unavailable")
				return
			}
			emailVerified = false
			var userID string
			err = pool.QueryRow(r.Context(),
				`INSERT INTO users (email, password_hash, role, email_verified) VALUES ($1, $2, 'customer', false) RETURNING id::text`,
				email, hash,
			).Scan(&userID)
			if err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23505" {
					writeJSONError(w, http.StatusConflict, "email_taken", "email taken")
					return
				}
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			token, err := emailverify.Create(r.Context(), rdb, userID)
			if err != nil {
				rollbackRegisterUser(r.Context(), pool, userID)
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			link := emailverify.VerifyLink(consoleURL, token)
			subject := "Verify your email"
			bodyText := "Use this link within 24 hours to verify your email and sign in:\n\n" + link + "\n"
			_ = mail.Send(r.Context(), smtpFrom, email, subject, bodyText)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		var userID string
		err = pool.QueryRow(r.Context(),
			`INSERT INTO users (email, password_hash, role, email_verified) VALUES ($1, $2, 'customer', $3) RETURNING id::text`,
			email, hash, emailVerified,
		).Scan(&userID)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				writeJSONError(w, http.StatusConflict, "email_taken", "email taken")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		token, err := newSessionToken()
		if err != nil {
			rollbackRegisterUser(r.Context(), pool, userID)
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !writeSessionRedisError(w, session.Save(r.Context(), rdb, userID, "customer", token)) {
			rollbackRegisterUser(r.Context(), pool, userID)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(registerResponse{Token: token, Role: "customer"})
	}
}

func rollbackRegisterUser(ctx context.Context, pool *pgxpool.Pool, userID string) {
	_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
}

func decodeRegisterRequest(w http.ResponseWriter, r *http.Request) (loginRequest, bool) {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxLoginBodyBytes))
	dec.DisallowUnknownFields()
	var req loginRequest
	if err := dec.Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "body_too_large", "body too large")
			return loginRequest{}, false
		}
		writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
		return loginRequest{}, false
	}
	return req, true
}
