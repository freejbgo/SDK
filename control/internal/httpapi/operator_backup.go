package httpapi

import (
	"net/http"
	"os"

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
		if err := databackup.RunNow(r.Context(), pool, url); err != nil {
			writeJSONError(w, http.StatusBadRequest, "backup_failed", err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}