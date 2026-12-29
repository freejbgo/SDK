package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func handlePostOperatorNodeTrust(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		sess, ok := requireOperator(w, r, rdb)
		if !ok {
			return
		}

		rawID := strings.TrimSpace(r.PathValue("id"))
		nodeID, err := uuid.Parse(rawID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		ctx := r.Context()
		var spki *string
		var trusted bool
		err = pool.QueryRow(ctx, `
			SELECT spki_sha256, trusted FROM access_nodes WHERE id = $1
		`, nodeID).Scan(&spki, &trusted)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "not_found", "not found")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		if spki == nil || strings.TrimSpace(*spki) == "" {
			writeJSONError(w, http.StatusConflict, "spki_required", "spki required")
			return
		}
		if trusted {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()

		tag, err := tx.Exec(ctx, `
			UPDATE access_nodes SET trusted = true WHERE id = $1 AND trusted = false
		`, nodeID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if tag.RowsAffected() == 0 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if _, err := tx.Exec(ctx, `UPDATE system_settings SET config_epoch = config_epoch + 1 WHERE id = 1`); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		writeOperatorAudit(ctx, pool, sess.UserID, "node.trust", "node", nodeID.String(), nil)

		w.WriteHeader(http.StatusNoContent)
	}
}
