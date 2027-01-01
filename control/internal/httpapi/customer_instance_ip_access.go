package httpapi

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func handleGetCustomerInstanceSessionIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return handleGetInstanceScopedIPAccess(pool, rdb, instanceIPScopeSession, false)
}

func handlePutCustomerInstanceSessionIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return handlePutInstanceScopedIPAccess(pool, rdb, instanceIPScopeSession, false)
}

func handleGetCustomerInstanceNodeIngressIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return handleGetInstanceScopedIPAccess(pool, rdb, instanceIPScopeNodeIngress, false)
}

func handlePutCustomerInstanceNodeIngressIPAccess(pool *pgxpool.Pool, rdb *redis.Client) http.HandlerFunc {
	return handlePutInstanceScopedIPAccess(pool, rdb, instanceIPScopeNodeIngress, false)
}