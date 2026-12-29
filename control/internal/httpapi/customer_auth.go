package httpapi

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/session"
)

func requireCustomer(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool, rdb *redis.Client) (session.ConsoleSession, bool) {
	token, ok := bearerConsoleToken(w, r.Header.Get("Authorization"))
	if !ok {
		return session.ConsoleSession{}, false
	}
	sess, err := session.Get(r.Context(), rdb, token)
	if err != nil {
		writeSessionRedisError(w, err)
		return session.ConsoleSession{}, false
	}
	if sess.Role != "customer" {
		writeJSONError(w, http.StatusForbidden, "forbidden", "forbidden")
		return session.ConsoleSession{}, false
	}
	status, err := customerUserStatus(r.Context(), pool, sess.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return session.ConsoleSession{}, false
		}
		writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
		return session.ConsoleSession{}, false
	}
	if status != "active" {
		writeCustomerFrozen(w)
		return session.ConsoleSession{}, false
	}
	return sess, true
}
