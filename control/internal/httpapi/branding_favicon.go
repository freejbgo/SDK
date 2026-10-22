package httpapi

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func handleGetBrandingFavicon(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}

		var favicon []byte
		var contentType *string
		err := pool.QueryRow(r.Context(),
			"SELECT favicon, favicon_content_type FROM system_settings WHERE id = 1",
		).Scan(&favicon, &contentType)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if len(favicon) == 0 {
			writeJSONError(w, http.StatusNotFound, "not_found", "not found")
			return
		}

		ct := "image/png"
		if contentType != nil && *contentType != "" {
			ct = *contentType
		}

		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", ct)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(favicon)
	}
}
