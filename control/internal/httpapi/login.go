package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/auth"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}

func handleLogin(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var req loginRequest
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		email, err := auth.NormalizeEmail(req.Email)
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "邮箱或密码错误")
			return
		}
		pwLen := len(req.Password)
		if pwLen < 8 || pwLen > 72 {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "邮箱或密码错误")
			return
		}

		var userID string
		var passwordHash string
		var role string
		err = pool.QueryRow(r.Context(),
			"SELECT id::text, password_hash, role FROM users WHERE email = $1",
			email,
		).Scan(&userID, &passwordHash, &role)
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "邮箱或密码错误")
			return
		}

		match, err := argon2id.ComparePasswordAndHash(req.Password, passwordHash)
		if err != nil || !match {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "邮箱或密码错误")
			return
		}

		token, err := newSessionToken()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		payload, err := json.Marshal(map[string]string{
			"userId": userID,
			"role":   role,
		})
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if err := rdb.Set(r.Context(), "console:"+token, payload, 12*time.Hour).Err(); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(loginResponse{Token: token, Role: role})
	}
}

func newSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
