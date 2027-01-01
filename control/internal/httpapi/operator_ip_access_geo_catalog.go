package httpapi

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func handleGetOperatorIPAccessGeoCatalog(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	_ = pool
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireOperator(w, r, rdb); !ok {
			return
		}
		writeIPAccessGeoCatalog(w)
	}
}