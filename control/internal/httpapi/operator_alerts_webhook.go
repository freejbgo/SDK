package httpapi

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/alertnotify"
)

func handlePostOperatorAlertsWebhookTest(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}
		if err := alertnotify.TestWebhook(r.Context(), pool); err != nil {
			if strings.Contains(err.Error(), "not configured") {
				writeJSONError(w, http.StatusConflict, "webhook_not_configured", "webhook not configured")
				return
			}
			writeJSONError(w, http.StatusBadGateway, "webhook_failed", "webhook delivery failed")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}