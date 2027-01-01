package httpapi

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/ipaccess"
)

func wrapIPAccessControl(pool *pgxpool.Pool, next http.Handler) http.Handler {
	_ = refreshIPAccessCache(context.Background(), pool)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scope := ipAccessScopeForPath(r.URL.Path, r.Method)
		if scope == "" {
			next.ServeHTTP(w, r)
			return
		}
		ip := sessionClientIP(r)
		ok, err := ipAccessAllowed(scope, ip)
		if err != nil || !ok {
			writeJSONError(w, http.StatusForbidden, "ip_not_allowed", "ip not allowed")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func ipAccessScopeForPath(path, method string) string {
	if path == "/healthz" {
		return ""
	}
	if path == "/v1/node/heartbeat" && method == http.MethodPost {
		return ""
	}
	if path == "/v1/session" && method == http.MethodPost {
		return ""
	}
	if path == "/v1/session/release" && method == http.MethodPost {
		return ""
	}
	return ipaccess.ScopeControl
}