package httpapi

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func handleGetOperatorInstanceSessionIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return handleGetInstanceScopedIPAccess(pool, rdb, instanceIPScopeSession, true)
}

func handlePutOperatorInstanceSessionIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return handlePutInstanceScopedIPAccess(pool, rdb, instanceIPScopeSession, true)
}

func handleGetOperatorInstanceNodeIngressIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return handleGetInstanceScopedIPAccess(pool, rdb, instanceIPScopeNodeIngress, true)
}

func handlePutOperatorInstanceNodeIngressIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return handlePutInstanceScopedIPAccess(pool, rdb, instanceIPScopeNodeIngress, true)
}