package httpapi

import (
	"net/http"

	"github.com/redis/go-redis/v9"
	"shield/control/internal/session"
)

// requireConsoleUser accepts any logged-in console role (customer or operator).
func requireConsoleUser(w http.ResponseWriter, r *http.Request, rdb *redis.Client) (session.ConsoleSession, bool) {
	token, ok := bearerConsoleToken(w, r.Header.Get("Authorization"))
	if !ok {
		return session.ConsoleSession{}, false
	}
	sess, err := session.Get(r.Context(), rdb, token)
	if err != nil {
		writeSessionRedisError(w, err)
		return session.ConsoleSession{}, false
	}
	if sess.Role != "customer" && sess.Role != "operator" {
		writeJSONError(w, http.StatusForbidden, "forbidden", "forbidden")
		return session.ConsoleSession{}, false
	}
	return sess, true
}