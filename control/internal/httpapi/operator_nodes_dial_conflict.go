package httpapi

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func nodeDialAddrTaken(ctx context.Context, pool *pgxpool.Pool, addr string) (bool, error) {
	var one int
	err := pool.QueryRow(ctx, `
		SELECT 1 FROM access_nodes
		WHERE dial_addr = $1::inet OR dial_addr6 = $1::inet
		LIMIT 1
	`, addr).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
