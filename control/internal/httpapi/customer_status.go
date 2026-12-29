package httpapi

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func customerUserStatus(ctx context.Context, pool *pgxpool.Pool, userID string) (string, error) {
	var status string
	err := pool.QueryRow(ctx, `SELECT status FROM users WHERE id = $1::uuid`, userID).Scan(&status)
	if err != nil {
		return "", err
	}
	return status, nil
}

func writeCustomerFrozen(w http.ResponseWriter) {
	writeJSONError(w, http.StatusUnauthorized, "unauthorized", "邮箱或密码错误")
}