package httpapi

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/databackup"
)

func handlePostOperatorBackupRun(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}
		url := os.Getenv("DATABASE_URL")
		if url == "" {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		extendControlWriteDeadline(w, 15*time.Minute)
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Minute)
		defer cancel()
		if err := databackup.RunNow(ctx, pool, url); err != nil {
			writeJSONError(w, http.StatusBadRequest, "backup_failed", "backup failed")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}