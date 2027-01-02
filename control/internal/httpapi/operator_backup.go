package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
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
		if err := databackup.RunManual(ctx, pool, url); err != nil {
			code, msg := backupRunErrorResponse(err)
			slog.Warn("operator backup run failed", "code", code, "err", err)
			writeJSONError(w, http.StatusBadRequest, code, msg)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func backupRunErrorResponse(err error) (code, message string) {
	switch {
	case errors.Is(err, databackup.ErrInvalidBackupDirectory):
		return "backup_directory_invalid", "invalid backup directory"
	case errors.Is(err, databackup.ErrBackupDisabled):
		return "backup_disabled", "backup disabled"
	default:
		if strings.Contains(err.Error(), "pg_dump") {
			return "backup_pg_dump_failed", "pg_dump failed"
		}
		return "backup_failed", "backup failed"
	}
}