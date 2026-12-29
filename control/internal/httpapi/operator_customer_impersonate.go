package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/session"
)

type operatorImpersonateResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
	Email string `json:"email"`
}

func handlePostOperatorCustomerImpersonate(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}
		customerID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "bad_request", "bad request")
			return
		}

		var userID string
		var email string
		var role string
		var status string
		err = pool.QueryRow(r.Context(),
			`SELECT id::text, email, role, status FROM users WHERE id = $1`,
			customerID,
		).Scan(&userID, &email, &role, &status)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if role != "customer" {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}
		if status != "active" {
			writeCustomerFrozen(w)
			return
		}

		token, err := newSessionToken()
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if !writeSessionRedisError(w, session.Save(r.Context(), rdb, userID, "customer", token)) {
			return
		}
		writeOperatorAudit(r.Context(), pool, sess.UserID, "customer.impersonate", "customer", customerID.String(), map[string]string{"email": email})

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(operatorImpersonateResponse{
			Token: token,
			Role:  "customer",
			Email: email,
		})
	}
}