package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/auth"
	"shield/control/internal/session"
)

type loginRequest struct {
	LoginName string `json:"loginName"`
	Password  string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}

const maxLoginBodyBytes = maxAPIBodyBytes

var comparePasswordAndHash = argon2id.ComparePasswordAndHash

var missingUserPasswordHash string

func init() {
	hash, err := argon2id.CreateHash("missing-user-placeholder", &argon2id.Params{
		Memory:      64 * 1024,
		Iterations:  2,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	})
	if err != nil {
		panic(err)
	}
	missingUserPasswordHash = hash
}

func handleLogin(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if !enforceIPRateLimit(w, r, rdb, "login", rateLimitMaxLoginPOST) {
			return
		}

		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}

		req, ok := decodeLoginRequest(w, r)
		if !ok {
			return
		}

		loginName, err := auth.NormalizeLoginName(req.LoginName)
		if err != nil {
			writeLoginUnauthorized(w)
			return
		}
		if !enforceRedisRateLimit(r.Context(), w, rdb, loginNameRateKey(loginName), rateLimitMaxLoginNamePOST, 60) {
			return
		}
		pwLen := len(req.Password)
		if pwLen < 8 || pwLen > 72 {
			writeLoginUnauthorized(w)
			return
		}

		var userID string
		var passwordHash string
		var role string
		var status string
		var emailVerified bool
		err = pool.QueryRow(r.Context(),
			"SELECT id::text, password_hash, role, status, email_verified FROM users WHERE login_name = $1",
			loginName,
		).Scan(&userID, &passwordHash, &role, &status, &emailVerified)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				_, _ = comparePasswordAndHash(req.Password, missingUserPasswordHash)
				writeLoginUnauthorized(w)
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		match, err := comparePasswordAndHash(req.Password, passwordHash)
		if err != nil || !match {
			writeLoginUnauthorized(w)
			return
		}
		if role == "customer" && status != "active" {
			writeLoginUnauthorized(w)
			return
		}
		if role == "customer" && !emailVerified {
			writeJSONError(w, http.StatusForbidden, "email_not_verified", "email not verified")
			return
		}

		token, err := newSessionToken()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !writeSessionRedisError(w, session.Save(r.Context(), rdb, userID, role, token)) {
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(loginResponse{Token: token, Role: role})
	}
}

func decodeLoginRequest(w http.ResponseWriter, r *http.Request) (loginRequest, bool) {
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

func writeLoginUnauthorized(w http.ResponseWriter) {
	writeJSONError(w, http.StatusUnauthorized, "unauthorized", "登录名或密码错误")
}

func newSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
