package httpapi

import (
	"net/http"

	"github.com/redis/go-redis/v9"
	"shield/control/internal/session"
)

func handleLogout(rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		token, ok := session.BearerToken(r.Header.Get("Authorization"))
		if !ok || token == "" {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		if err := session.Delete(r.Context(), rdb, token); err != nil {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
