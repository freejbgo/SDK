package httpapi

import (
	"errors"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const maxBrandingUploadBodyBytes = 1 << 20
const maxBrandingFileBytes = 512 << 10

func handlePutOperatorLogo(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.NotFound(w, r)
			return
		}
		if !isMultipartFormContentType(r.Header.Get("Content-Type")) {
			writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxBrandingUploadBodyBytes)
		if err := r.ParseMultipartForm(maxBrandingUploadBodyBytes); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeJSONError(w, http.StatusRequestEntityTooLarge, "body_too_large", "body too large")
				return
			}
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		if r.MultipartForm != nil && len(r.MultipartForm.File) > 0 {
			if _, ok := r.MultipartForm.File["file"]; !ok {
				writeJSONError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "unsupported media type")
				return
			}
		}

		file, _, err := r.FormFile("file")
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		defer file.Close()

		data, err := io.ReadAll(io.LimitReader(file, maxBrandingFileBytes+1))
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}
		if len(data) > maxBrandingFileBytes {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}
		if !isPNG(data) {
			writeJSONError(w, http.StatusBadRequest, "invalid_body", "invalid body")
			return
		}

		_, err = pool.Exec(r.Context(), "UPDATE system_settings SET logo_png = $1 WHERE id = 1", data)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internal", "internal error")
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
	}
}
