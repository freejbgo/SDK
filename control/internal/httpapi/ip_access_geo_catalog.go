package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/ipaccess"
)

func writeIPAccessGeoCatalog(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"continents": ipaccess.GeoCatalog(),
	})
}

func handleGetCustomerIPAccessGeoCatalog(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	_ = pool
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		if _, ok := requireCustomer(w, r, pool, rdb); !ok {
			return
		}
		writeIPAccessGeoCatalog(w)
	}
}