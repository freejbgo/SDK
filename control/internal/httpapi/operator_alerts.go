package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/alertnotify"
)

func handleGetOperatorAlerts(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		ctx := r.Context()
		items, err := alertnotify.List(ctx, pool)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if items == nil {
			items = []alertnotify.Alert{}
		}
		webhookURL, _ := alertnotify.WebhookURL(ctx, pool)
		configured := strings.TrimSpace(webhookURL) != ""

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items":              items,
			"webhookConfigured":  configured,
			"thresholds": map[string]string{
				"nodeOfflineAfter":     alertnotify.NodeOfflineAfter.String(),
				"instanceExpireWarn": alertnotify.InstanceExpireWarn.String(),
			},
		})
	}
}