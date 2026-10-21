package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/redis/go-redis/v9"
	"shield/control/internal/session"
)

func handleSessionWhoami(rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := session.BearerToken(r.Header.Get("Authorization"))
		if !ok {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		sess, err := session.Get(r.Context(), rdb, token)
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "unauthorized")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"role": sess.Role,
		})
	}
}
