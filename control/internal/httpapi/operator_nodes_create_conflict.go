package httpapi

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func nodeCreateConflictCode(ctx context.Context, pool *pgxpool.Pool, name, host, dialAddr string, dialAddr6SQL interface{}) (string, error) {
	var one int
	err := pool.QueryRow(ctx, `SELECT 1 FROM access_nodes WHERE name = $1 LIMIT 1`, name).Scan(&one)
	if err == nil {
		return "name_taken", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	err = pool.QueryRow(ctx, `SELECT 1 FROM access_nodes WHERE host = $1 LIMIT 1`, host).Scan(&one)
	if err == nil {
		return "host_taken", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	err = pool.QueryRow(ctx, `SELECT 1 FROM access_nodes WHERE dial_addr = $1::inet LIMIT 1`, dialAddr).Scan(&one)
	if err == nil {
		return "dial_addr_taken", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	err = pool.QueryRow(ctx, `SELECT 1 FROM access_nodes WHERE dial_addr6 = $1::inet LIMIT 1`, dialAddr).Scan(&one)
	if err == nil {
		return "dial_addr_taken", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	if dialAddr6SQL != nil {
		d6 := dialAddr6SQL.(string)
		err = pool.QueryRow(ctx, `
			SELECT 1 FROM access_nodes
			WHERE dial_addr = $1::inet OR dial_addr6 = $1::inet
			LIMIT 1
		`, d6).Scan(&one)
		if err == nil {
			return "dial_addr_taken", nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
	}
	return "", nil
}
