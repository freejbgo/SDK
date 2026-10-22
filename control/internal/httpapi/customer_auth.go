package httpapi

import (
	"net/http"

	"github.com/redis/go-redis/v9"
	"shield/control/internal/session"
)

func requireCustomer(w http.ResponseWriter, r *http.Request, rdb *redis.Client) (session.ConsoleSession, bool) {
	token, ok := session.BearerToken(r.Header.Get("Authorization"))
	if !ok || token == "" {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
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
	return sess, true
}
